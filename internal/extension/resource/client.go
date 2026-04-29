package resource

import (
	"context"
)

type ExtensionClient interface {
	Create(ctx context.Context, ext Extension) error
	Get(ctx context.Context, name string, dest Extension) error
	List(ctx context.Context, gvk GroupVersionKind, opts ListOptions) ([]Extension, error)
	Count(ctx context.Context, gvk GroupVersionKind, opts ListOptions) (int64, error)
	Update(ctx context.Context, ext Extension) error
	Delete(ctx context.Context, name string, gvk GroupVersionKind) error
}

type DefaultExtensionClient struct {
	store  ExtensionStore
	scheme *SchemeManager
}

func NewExtensionClient(store ExtensionStore, scheme *SchemeManager) *DefaultExtensionClient {
	return &DefaultExtensionClient{
		store:  store,
		scheme: scheme,
	}
}

func (c *DefaultExtensionClient) Create(ctx context.Context, ext Extension) error {
	return c.store.Create(ctx, ext)
}

func (c *DefaultExtensionClient) Get(ctx context.Context, name string, dest Extension) error {
	gvk := GroupVersionKind{
		Group:   extGroupVersion(dest.GetAPIVersion()),
		Version: extVersion(dest.GetAPIVersion()),
		Kind:    dest.GetKind(),
	}
	return c.store.Get(ctx, name, gvk, dest)
}

func (c *DefaultExtensionClient) List(ctx context.Context, gvk GroupVersionKind, opts ListOptions) ([]Extension, error) {
	return c.store.List(ctx, gvk, opts)
}

func (c *DefaultExtensionClient) Count(ctx context.Context, gvk GroupVersionKind, opts ListOptions) (int64, error) {
	return c.store.Count(ctx, gvk, opts)
}

func (c *DefaultExtensionClient) Update(ctx context.Context, ext Extension) error {
	return c.store.Update(ctx, ext)
}

func (c *DefaultExtensionClient) Delete(ctx context.Context, name string, gvk GroupVersionKind) error {
	return c.store.Delete(ctx, name, gvk)
}

func extGroupVersion(apiVersion string) string {
	for i := len(apiVersion) - 1; i >= 0; i-- {
		if apiVersion[i] == '/' {
			return apiVersion[:i]
		}
	}
	return ""
}

func extVersion(apiVersion string) string {
	for i := len(apiVersion) - 1; i >= 0; i-- {
		if apiVersion[i] == '/' {
			return apiVersion[i+1:]
		}
	}
	return apiVersion
}
