package shared

import (
	"context"

	"openolah/internal/extension/resource"
)

var ExtClient resource.ExtensionClient

func SetExtensionClient(client resource.ExtensionClient) {
	ExtClient = client
}

func CreateExtension(ctx context.Context, ext resource.Extension) error {
	return ExtClient.Create(ctx, ext)
}

func GetExtension(ctx context.Context, name string, dest resource.Extension) error {
	return ExtClient.Get(ctx, name, dest)
}

func ListExtensions(ctx context.Context, gvk resource.GroupVersionKind, opts resource.ListOptions) ([]resource.Extension, error) {
	return ExtClient.List(ctx, gvk, opts)
}

func UpdateExtension(ctx context.Context, ext resource.Extension) error {
	return ExtClient.Update(ctx, ext)
}

func DeleteExtension(ctx context.Context, name string, gvk resource.GroupVersionKind) error {
	return ExtClient.Delete(ctx, name, gvk)
}

type ContentUpdateParam struct {
	Raw     string `json:"raw"`
	Content string `json:"content"`
	RawType string `json:"rawType"`
	Version int    `json:"version,omitempty"`
}
