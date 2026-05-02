package service

import (
	"context"

	"openolah/internal/extension/content"
	"openolah/internal/extension/resource"
)

type PageService interface {
	CreatePage(ctx context.Context, page *content.SinglePage) error
	GetPage(ctx context.Context, name string) (*content.SinglePage, error)
	ListPages(ctx context.Context, opts resource.ListOptions) ([]content.SinglePage, error)
	UpdatePage(ctx context.Context, page *content.SinglePage) error
	DeletePage(ctx context.Context, name string) error
	CountPages(ctx context.Context, opts resource.ListOptions) (int64, error)
}

type pageService struct {
	client resource.ExtensionClient
}

func NewPageService(client resource.ExtensionClient) PageService {
	return &pageService{client: client}
}

func (s *pageService) CreatePage(ctx context.Context, page *content.SinglePage) error {
	return s.client.Create(ctx, page)
}

func (s *pageService) GetPage(ctx context.Context, name string) (*content.SinglePage, error) {
	page := content.NewSinglePage("")
	if err := s.client.Get(ctx, name, page); err != nil {
		return nil, err
	}
	if page.Metadata.Labels == nil {
		page.Metadata.Labels = make(map[string]string)
	}
	if page.Metadata.Annotations == nil {
		page.Metadata.Annotations = make(map[string]string)
	}
	return page, nil
}

func (s *pageService) ListPages(ctx context.Context, opts resource.ListOptions) ([]content.SinglePage, error) {
	gvk := resource.GroupVersionKind{
		Group:   content.SinglePageGroup,
		Version: content.SinglePageVersion,
		Kind:    content.SinglePageKind,
	}
	exts, err := s.client.List(ctx, gvk, opts)
	if err != nil {
		return nil, err
	}
	pages := make([]content.SinglePage, 0, len(exts))
	for _, ext := range exts {
		if page, ok := ext.(*content.SinglePage); ok {
			pages = append(pages, *page)
		}
	}
	return pages, nil
}

func (s *pageService) UpdatePage(ctx context.Context, page *content.SinglePage) error {
	return s.client.Update(ctx, page)
}

func (s *pageService) DeletePage(ctx context.Context, name string) error {
	gvk := resource.GroupVersionKind{
		Group:   content.SinglePageGroup,
		Version: content.SinglePageVersion,
		Kind:    content.SinglePageKind,
	}
	return s.client.Delete(ctx, name, gvk)
}

func (s *pageService) CountPages(ctx context.Context, opts resource.ListOptions) (int64, error) {
	gvk := resource.GroupVersionKind{
		Group:   content.SinglePageGroup,
		Version: content.SinglePageVersion,
		Kind:    content.SinglePageKind,
	}
	return s.client.Count(ctx, gvk, opts)
}
