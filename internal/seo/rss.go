package seo

import (
	"context"
	"encoding/xml"
	"fmt"
	"os"
	"strings"
	"time"

	"openolah/internal/extension/content"
	"openolah/internal/extension/resource"
	"openolah/internal/queue"
)

const (
	TaskTypeRSSGenerate = "rss_generate"
	RSSFilePath         = "public/rss.xml"
	RSSMaxItems         = 50
)

type RSSItem struct {
	Title       string
	Link        string
	Description string
	PubDate     time.Time
	Guid        string
	Category    string
}

type RSSFeed struct {
	XMLName xml.Name `xml:"rss"`
	Version string   `xml:"version,attr"`
	Channel RSSChannel
}

type RSSChannel struct {
	XMLName       xml.Name  `xml:"channel"`
	Title         string    `xml:"title"`
	Link          string    `xml:"link"`
	Description   string    `xml:"description"`
	Language      string    `xml:"language"`
	LastBuildDate string    `xml:"lastBuildDate"`
	AtomLink      string    `xml:"atom:link"`
	Items         []RSSItem `xml:"item"`
}

type RSSGenerator struct {
	client      resource.ExtensionClient
	queue       queue.Queue
	siteURL     string
	siteName    string
	description string
	cacheTTL    time.Duration
}

func NewRSSGenerator(client resource.ExtensionClient, q queue.Queue, siteURL, siteName, description string) *RSSGenerator {
	return &RSSGenerator{
		client:      client,
		queue:       q,
		siteURL:     siteURL,
		siteName:    siteName,
		description: description,
		cacheTTL:    24 * time.Hour,
	}
}

func (r *RSSGenerator) EnqueueGenerate(ctx context.Context) error {
	task := queue.NewTask("", TaskTypeRSSGenerate, map[string]interface{}{
		"site_url":    r.siteURL,
		"site_name":   r.siteName,
		"description": r.description,
	}, 3)
	return r.queue.Enqueue(ctx, task)
}

func (r *RSSGenerator) GenerateSync() error {
	ctx, cancel := context.WithTimeout(context.Background(), 25*time.Second)
	defer cancel()

	items, err := r.collectItems(ctx)
	if err != nil {
		return fmt.Errorf("failed to collect RSS items: %w", err)
	}

	xmlData, err := r.buildXML(items)
	if err != nil {
		return fmt.Errorf("failed to build RSS XML: %w", err)
	}

	oldContent, _ := os.ReadFile(RSSFilePath)

	if err := os.WriteFile(RSSFilePath, []byte(xmlData), 0644); err != nil {
		if len(oldContent) > 0 {
			os.WriteFile(RSSFilePath, oldContent, 0644)
		}
		return fmt.Errorf("failed to write RSS file: %w", err)
	}

	return nil
}

func (r *RSSGenerator) collectItems(ctx context.Context) ([]RSSItem, error) {
	var items []RSSItem

	gvk := resource.GroupVersionKind{
		Group:   content.PostGroup,
		Version: content.PostVersion,
		Kind:    content.PostKind,
	}

	opts := resource.ListOptions{
		Labels: map[string]string{
			content.PostLabelPublished: "true",
		},
		SortBy:   "metadata.creationTimestamp",
		SortDesc: true,
		Page:     1,
		PageSize: RSSMaxItems,
	}

	exts, err := r.client.List(ctx, gvk, opts)
	if err != nil {
		return nil, err
	}

	for _, ext := range exts {
		post, ok := ext.(*content.Post)
		if !ok {
			continue
		}

		description := post.Status.Excerpt
		if description == "" && post.Spec.Excerpt.Raw != "" {
			description = post.Spec.Excerpt.Raw
		}

		category := ""
		if len(post.Spec.Categories) > 0 {
			category = post.Spec.Categories[0]
		}

		pubDate := time.Now()
		if post.Spec.PublishTime != nil {
			pubDate = *post.Spec.PublishTime
		} else {
			pubDate = post.Metadata.CreationTimestamp
		}

		items = append(items, RSSItem{
			Title:       post.Spec.Title,
			Link:        r.siteURL + "/post/" + post.Spec.Slug,
			Description: description,
			PubDate:     pubDate,
			Guid:        r.siteURL + "/post/" + post.Spec.Slug,
			Category:    category,
		})
	}

	return items, nil
}

func (r *RSSGenerator) buildXML(items []RSSItem) (string, error) {
	rssItems := make([]RSSItem, len(items))
	for i, item := range items {
		rssItems[i] = RSSItem{
			Title:       item.Title,
			Link:        item.Link,
			Description: item.Description,
			PubDate:     item.PubDate,
			Guid:        item.Guid,
			Category:    item.Category,
		}
	}

	feed := RSSFeed{
		Version: "2.0",
		Channel: RSSChannel{
			Title:         r.siteName,
			Link:          r.siteURL,
			Description:   r.description,
			Language:      "zh-cn",
			LastBuildDate: time.Now().Format(time.RFC1123Z),
			AtomLink:      r.siteURL + "/rss.xml",
			Items:         rssItems,
		},
	}

	output, err := xml.MarshalIndent(feed, "", "  ")
	if err != nil {
		return "", err
	}

	header := []byte("<?xml version=\"1.0\" encoding=\"UTF-8\"?>\n")
	return string(header) + string(output), nil
}

func (r *RSSGenerator) GetRSS() ([]byte, error) {
	data, err := os.ReadFile(RSSFilePath)
	if err != nil {
		if os.IsNotExist(err) {
			if err := r.GenerateSync(); err != nil {
				return nil, err
			}
			return os.ReadFile(RSSFilePath)
		}
		return nil, err
	}
	return data, nil
}

func sanitizeXML(str string) string {
	str = strings.ReplaceAll(str, "&", "&amp;")
	str = strings.ReplaceAll(str, "<", "&lt;")
	str = strings.ReplaceAll(str, ">", "&gt;")
	str = strings.ReplaceAll(str, "\"", "&quot;")
	str = strings.ReplaceAll(str, "'", "&apos;")
	return str
}
