package service

import (
	"context"

	"openolah/internal/extension/content"
	"openolah/internal/extension/resource"
)

type PostService interface {
	CreatePost(ctx context.Context, post *content.Post) error
	GetPost(ctx context.Context, name string) (*content.Post, error)
	ListPosts(ctx context.Context, opts resource.ListOptions) ([]content.Post, error)
	DeletePost(ctx context.Context, name string) error
}

type postService struct {
	client resource.ExtensionClient
}

func NewPostService(client resource.ExtensionClient) PostService {
	return &postService{client: client}
}

func (s *postService) CreatePost(ctx context.Context, post *content.Post) error {
	return s.client.Create(ctx, post)
}

func (s *postService) GetPost(ctx context.Context, name string) (*content.Post, error) {
	post := &content.Post{}
	err := s.client.Get(ctx, name, post)
	if err != nil {
		return nil, err
	}
	return post, nil
}

func (s *postService) ListPosts(ctx context.Context, opts resource.ListOptions) ([]content.Post, error) {
	gvk := resource.GroupVersionKind{
		Group:   content.PostGroup,
		Version: content.PostVersion,
		Kind:    content.PostKind,
	}
	exts, err := s.client.List(ctx, gvk, opts)
	if err != nil {
		return nil, err
	}
	posts := make([]content.Post, 0, len(exts))
	for _, ext := range exts {
		if p, ok := ext.(*content.Post); ok {
			posts = append(posts, *p)
		}
	}
	return posts, nil
}

func (s *postService) DeletePost(ctx context.Context, name string) error {
	gvk := resource.GroupVersionKind{
		Group:   content.PostGroup,
		Version: content.PostVersion,
		Kind:    content.PostKind,
	}
	return s.client.Delete(ctx, name, gvk)
}
