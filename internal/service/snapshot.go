package service

import (
	"context"

	"openolah/internal/extension/content"
	"openolah/internal/extension/resource"
)

type SnapshotService interface {
	GetSnapshot(ctx context.Context, name string) (*content.Snapshot, error)
	ListSnapshots(ctx context.Context, opts resource.ListOptions) ([]content.Snapshot, error)
	CreateSnapshot(ctx context.Context, snapshot *content.Snapshot) error
}

type snapshotService struct {
	client resource.ExtensionClient
}

func NewSnapshotService(client resource.ExtensionClient) SnapshotService {
	return &snapshotService{client: client}
}

func (s *snapshotService) GetSnapshot(ctx context.Context, name string) (*content.Snapshot, error) {
	snap := content.NewSnapshot("")
	if err := s.client.Get(ctx, name, snap); err != nil {
		return nil, err
	}
	return snap, nil
}

func (s *snapshotService) ListSnapshots(ctx context.Context, opts resource.ListOptions) ([]content.Snapshot, error) {
	gvk := resource.GroupVersionKind{
		Group:   content.SnapshotGroup,
		Version: content.SnapshotVersion,
		Kind:    content.SnapshotKind,
	}
	exts, err := s.client.List(ctx, gvk, opts)
	if err != nil {
		return nil, err
	}
	snapshots := make([]content.Snapshot, 0, len(exts))
	for _, ext := range exts {
		if snap, ok := ext.(*content.Snapshot); ok {
			snapshots = append(snapshots, *snap)
		}
	}
	return snapshots, nil
}

func (s *snapshotService) CreateSnapshot(ctx context.Context, snapshot *content.Snapshot) error {
	return s.client.Create(ctx, snapshot)
}
