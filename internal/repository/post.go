package repository

import (
	"context"

	"openolah/internal/extension/content"
	"openolah/internal/extension/resource"
)

type PostRepository interface {
	Save(ctx context.Context, post *content.Post) error
	FindByName(ctx context.Context, name string) (*content.Post, error)
	FindAll(ctx context.Context, opts resource.ListOptions) ([]content.Post, error)
	Delete(ctx context.Context, name string) error
}

type postRepository struct {
	client resource.ExtensionClient
}

func NewPostRepository(client resource.ExtensionClient) PostRepository {
	return &postRepository{client: client}
}

func (r *postRepository) Save(ctx context.Context, post *content.Post) error {
	return r.client.Create(ctx, post)
}

func (r *postRepository) FindByName(ctx context.Context, name string) (*content.Post, error) {
	post := content.NewPost(name)
	err := r.client.Get(ctx, name, post)
	if err != nil {
		return nil, err
	}
	return post, nil
}

func (r *postRepository) FindAll(ctx context.Context, opts resource.ListOptions) ([]content.Post, error) {
	gvk := resource.GroupVersionKind{
		Group:   content.PostGroup,
		Version: content.PostVersion,
		Kind:    content.PostKind,
	}
	exts, err := r.client.List(ctx, gvk, opts)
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

func (r *postRepository) Delete(ctx context.Context, name string) error {
	gvk := resource.GroupVersionKind{
		Group:   content.PostGroup,
		Version: content.PostVersion,
		Kind:    content.PostKind,
	}
	return r.client.Delete(ctx, name, gvk)
}
