package service

import (
	"context"

	"openolah/internal/extension/content"
	"openolah/internal/extension/resource"
)

type CategoryService interface {
	CreateCategory(ctx context.Context, category *content.Category) error
	GetCategory(ctx context.Context, name string) (*content.Category, error)
	ListCategories(ctx context.Context, opts resource.ListOptions) ([]content.Category, error)
	UpdateCategory(ctx context.Context, category *content.Category) error
	DeleteCategory(ctx context.Context, name string) error
}

type categoryService struct {
	client resource.ExtensionClient
}

func NewCategoryService(client resource.ExtensionClient) CategoryService {
	return &categoryService{client: client}
}

func (s *categoryService) CreateCategory(ctx context.Context, category *content.Category) error {
	return s.client.Create(ctx, category)
}

func (s *categoryService) GetCategory(ctx context.Context, name string) (*content.Category, error) {
	category := content.NewCategory("")
	if err := s.client.Get(ctx, name, category); err != nil {
		return nil, err
	}
	return category, nil
}

func (s *categoryService) ListCategories(ctx context.Context, opts resource.ListOptions) ([]content.Category, error) {
	gvk := resource.GroupVersionKind{
		Group:   content.CategoryGroup,
		Version: content.CategoryVersion,
		Kind:    content.CategoryKind,
	}
	exts, err := s.client.List(ctx, gvk, opts)
	if err != nil {
		return nil, err
	}
	categories := make([]content.Category, 0, len(exts))
	for _, ext := range exts {
		if cat, ok := ext.(*content.Category); ok {
			categories = append(categories, *cat)
		}
	}
	return categories, nil
}

func (s *categoryService) UpdateCategory(ctx context.Context, category *content.Category) error {
	return s.client.Update(ctx, category)
}

func (s *categoryService) DeleteCategory(ctx context.Context, name string) error {
	gvk := resource.GroupVersionKind{
		Group:   content.CategoryGroup,
		Version: content.CategoryVersion,
		Kind:    content.CategoryKind,
	}
	return s.client.Delete(ctx, name, gvk)
}
