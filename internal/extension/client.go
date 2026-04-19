package extension

import (
	"context"
	"time"
)

type ExtensionClient interface {
	GetName() string
	GetVersion() string
	Execute(ctx context.Context, operation string, params map[string]interface{}) (interface{}, error)
	Install(ctx context.Context) error
	Uninstall(ctx context.Context) error
	Enable(ctx context.Context) error
	Disable(ctx context.Context) error
	IsEnabled() bool
}

type BaseExtensionClient struct {
	Name    string
	Version string
	Enabled bool
}

func (c *BaseExtensionClient) GetName() string {
	return c.Name
}

func (c *BaseExtensionClient) GetVersion() string {
	return c.Version
}

func (c *BaseExtensionClient) IsEnabled() bool {
	return c.Enabled
}

func (c *BaseExtensionClient) Execute(ctx context.Context, operation string, params map[string]interface{}) (interface{}, error) {
	return nil, nil
}

func (c *BaseExtensionClient) Install(ctx context.Context) error {
	return nil
}

func (c *BaseExtensionClient) Uninstall(ctx context.Context) error {
	return nil
}

func (c *BaseExtensionClient) Enable(ctx context.Context) error {
	c.Enabled = true
	return nil
}

func (c *BaseExtensionClient) Disable(ctx context.Context) error {
	c.Enabled = false
	return nil
}

type ExtensionEvent struct {
	Type      string
	Extension Extension
	Timestamp time.Time
	Data      map[string]interface{}
}

type EventPublisher interface {
	Publish(ctx context.Context, event ExtensionEvent) error
	Subscribe(eventType string, handler func(event ExtensionEvent)) error
}

type DefaultEventPublisher struct {
	handlers map[string][]func(event ExtensionEvent)
}

func NewDefaultEventPublisher() *DefaultEventPublisher {
	return &DefaultEventPublisher{
		handlers: make(map[string][]func(event ExtensionEvent)),
	}
}

func (p *DefaultEventPublisher) Publish(ctx context.Context, event ExtensionEvent) error {
	handlers := p.handlers[event.Type]
	for _, handler := range handlers {
		handler(event)
	}
	handlers = p.handlers["*"]
	for _, handler := range handlers {
		handler(event)
	}
	return nil
}

func (p *DefaultEventPublisher) Subscribe(eventType string, handler func(event ExtensionEvent)) error {
	p.handlers[eventType] = append(p.handlers[eventType], handler)
	return nil
}
