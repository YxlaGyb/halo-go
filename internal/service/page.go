package service

import (
	"context"

	"github.com/rs/zerolog/log"

	"openolah/internal/extension/content"
	"openolah/internal/extension/resource"
	"openolah/internal/search"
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
	client       resource.ExtensionClient
	snapService  SnapshotService
	searchEngine search.SearchEngine
}

func NewPageService(client resource.ExtensionClient, searchEngine search.SearchEngine) PageService {
	return &pageService{
		client:       client,
		snapService:  NewSnapshotService(client),
		searchEngine: searchEngine,
	}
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
	err := s.client.Update(ctx, page)
	if err != nil {
		return err
	}
	s.indexPageAsync(page)
	return nil
}

func (s *pageService) DeletePage(ctx context.Context, name string) error {
	gvk := resource.GroupVersionKind{
		Group:   content.SinglePageGroup,
		Version: content.SinglePageVersion,
		Kind:    content.SinglePageKind,
	}
	err := s.client.Delete(ctx, name, gvk)
	if err != nil {
		return err
	}
	s.deletePageIndexAsync(name)
	return nil
}

func (s *pageService) CountPages(ctx context.Context, opts resource.ListOptions) (int64, error) {
	gvk := resource.GroupVersionKind{
		Group:   content.SinglePageGroup,
		Version: content.SinglePageVersion,
		Kind:    content.SinglePageKind,
	}
	return s.client.Count(ctx, gvk, opts)
}

func (s *pageService) indexPageAsync(page *content.SinglePage) {
	if s.searchEngine == nil || !s.searchEngine.Available() {
		return
	}
	go func() {
		contentStr := ""
		if page.Spec.ReleaseSnapshot != "" {
			snap, err := s.snapService.GetSnapshot(context.Background(), page.Spec.ReleaseSnapshot)
			if err == nil {
				contentStr = snap.Spec.Content
			}
		}
		doc := search.ConvertSinglePageToDocument(page, contentStr)
		if err := s.searchEngine.AddOrUpdate([]*search.Document{doc}); err != nil {
			log.Error().Err(err).Str("pageName", page.Metadata.Name).Msg("Failed to index page")
		} else {
			log.Debug().Str("pageName", page.Metadata.Name).Msg("Page indexed successfully")
		}
	}()
}

func (s *pageService) deletePageIndexAsync(pageName string) {
	if s.searchEngine == nil || !s.searchEngine.Available() {
		return
	}
	go func() {
		docID := search.DocumentTypeSinglePage + "-" + pageName
		if err := s.searchEngine.Delete([]string{docID}); err != nil {
			log.Error().Err(err).Str("pageName", pageName).Msg("Failed to delete page index")
		} else {
			log.Debug().Str("pageName", pageName).Msg("Page index deleted successfully")
		}
	}()
}
