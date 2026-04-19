package notification

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"html/template"
	"net/smtp"
	"strings"
	"sync"
	"time"
)

type EmailConfig struct {
	SMTPHost    string
	SMTPPort    int
	Username    string
	Password    string
	FromEmail   string
	FromName    string
	UseTLS      bool
	TemplateDir string
}

type EmailNotification struct {
	To          []string
	CC          []string
	BCC         []string
	Subject     string
	Body        string
	HTMLBody    string
	Attachments []string
}

type EmailChannel struct {
	config EmailConfig
	lock   sync.Mutex
}

func NewEmailChannel(config EmailConfig) *EmailChannel {
	return &EmailChannel{
		config: config,
	}
}

func (e *EmailChannel) Name() string {
	return "email"
}

func (e *EmailChannel) Send(ctx context.Context, notification *Notification) error {
	emailData := EmailNotification{
		To:       []string{fmt.Sprintf("user%d@example.com", notification.UserID)},
		Subject:  notification.Title,
		HTMLBody: notification.Content,
	}

	if notification.Metadata != nil {
		var meta map[string]interface{}
		if err := json.Unmarshal(notification.Metadata, &meta); err == nil {
			if em, ok := meta["email"].(map[string]interface{}); ok {
				if to, ok := em["to"].([]interface{}); ok {
					emailData.To = make([]string, len(to))
					for i, t := range to {
						if s, ok := t.(string); ok {
							emailData.To[i] = s
						}
					}
				}
				if subject, ok := em["subject"].(string); ok {
					emailData.Subject = subject
				}
				if body, ok := em["body"].(string); ok {
					emailData.Body = body
				}
				if htmlBody, ok := em["html_body"].(string); ok {
					emailData.HTMLBody = htmlBody
				}
			}
		}
	}

	return e.sendEmail(ctx, emailData)
}

func (e *EmailChannel) sendEmail(ctx context.Context, email EmailNotification) error {
	e.lock.Lock()
	defer e.lock.Unlock()

	var msg bytes.Buffer
	msg.WriteString(fmt.Sprintf("From: %s <%s>\r\n", e.config.FromName, e.config.FromEmail))
	msg.WriteString(fmt.Sprintf("To: %s\r\n", strings.Join(email.To, ",")))

	if len(email.CC) > 0 {
		msg.WriteString(fmt.Sprintf("Cc: %s\r\n", strings.Join(email.CC, ",")))
	}

	msg.WriteString(fmt.Sprintf("Subject: %s\r\n", email.Subject))
	msg.WriteString("MIME-Version: 1.0\r\n")

	if email.HTMLBody != "" {
		msg.WriteString("Content-Type: text/html; charset=UTF-8\r\n")
		msg.WriteString("\r\n")
		msg.WriteString(email.HTMLBody)
	} else if email.Body != "" {
		msg.WriteString("Content-Type: text/plain; charset=UTF-8\r\n")
		msg.WriteString("\r\n")
		msg.WriteString(email.Body)
	}

	auth := smtp.PlainAuth("", e.config.Username, e.config.Password, e.config.SMTPHost)

	addr := fmt.Sprintf("%s:%d", e.config.SMTPHost, e.config.SMTPPort)

	allRecipients := make([]string, 0, len(email.To)+len(email.CC)+len(email.BCC))
	allRecipients = append(allRecipients, email.To...)
	allRecipients = append(allRecipients, email.CC...)
	allRecipients = append(allRecipients, email.BCC...)

	sendCtx, cancel := context.WithTimeout(ctx, 30*time.Second)
	defer cancel()

	done := make(chan error, 1)
	go func() {
		done <- smtp.SendMail(addr, auth, e.config.FromEmail, allRecipients, msg.Bytes())
	}()

	select {
	case <-sendCtx.Done():
		return fmt.Errorf("email send timeout")
	case err := <-done:
		if err != nil {
			return fmt.Errorf("failed to send email: %w", err)
		}
	}

	return nil
}

func (e *EmailChannel) SendTemplate(ctx context.Context, to []string, subject, templateName string, data interface{}) error {
	if e.config.TemplateDir == "" {
		return fmt.Errorf("template directory not configured")
	}

	tmpl, err := template.ParseFiles(e.config.TemplateDir + "/" + templateName)
	if err != nil {
		return fmt.Errorf("failed to parse template: %w", err)
	}

	var buf bytes.Buffer
	if err := tmpl.Execute(&buf, data); err != nil {
		return fmt.Errorf("failed to execute template: %w", err)
	}

	email := EmailNotification{
		To:       to,
		Subject:  subject,
		HTMLBody: buf.String(),
	}

	return e.sendEmail(ctx, email)
}

func (e *EmailChannel) SendBatch(ctx context.Context, emails []EmailNotification) error {
	var wg sync.WaitGroup
	errCh := make(chan error, len(emails))

	for _, email := range emails {
		wg.Add(1)
		go func(em EmailNotification) {
			defer wg.Done()
			if err := e.sendEmail(ctx, em); err != nil {
				errCh <- err
			}
		}(email)
	}

	wg.Wait()
	close(errCh)

	var errors []error
	for err := range errCh {
		errors = append(errors, err)
	}

	if len(errors) > 0 {
		return fmt.Errorf("failed to send %d emails", len(errors))
	}

	return nil
}

func encodeRFC2047Word(word string) string {
	encoded := base64.StdEncoding.EncodeToString([]byte(word))
	return "=?UTF-8?B?" + encoded + "?="
}
