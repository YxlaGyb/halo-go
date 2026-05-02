package service

import (
	"context"

	"openolah/internal/extension/content"
	"openolah/internal/extension/resource"
)

type TagService interface {
	GetTag(ctx context.Context, name string) (*content.Tag, error)
}

type tagService struct {
	client resource.ExtensionClient
}

func NewTagService(client resource.ExtensionClient) TagService {
	return &tagService{client: client}
}

func (s *tagService) GetTag(ctx context.Context, name string) (*content.Tag, error) {
	tag := content.NewTag("")
	if err := s.client.Get(ctx, name, tag); err != nil {
		return nil, err
	}
	return tag, nil
}
