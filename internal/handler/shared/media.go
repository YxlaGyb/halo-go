package shared

import (
	"context"

	"openolah/internal/extension/content"
	"openolah/internal/extension/core"
	"openolah/internal/extension/resource"
)

func ListMediaFiles(ctx context.Context, opts resource.ListOptions) ([]core.MediaFile, error) {
	gvk := resource.GroupVersionKind{
		Group:   core.MediaFileGroup,
		Version: core.MediaFileVersion,
		Kind:    core.MediaFileKind,
	}
	exts, err := ExtClient.List(ctx, gvk, opts)
	if err != nil {
		return nil, err
	}
	files := make([]core.MediaFile, 0, len(exts))
	for _, ext := range exts {
		if mf, ok := ext.(*core.MediaFile); ok {
			files = append(files, *mf)
		}
	}
	return files, nil
}

func GetMediaFile(ctx context.Context, name string) (*core.MediaFile, error) {
	mf := core.NewMediaFile(name)
	if err := ExtClient.Get(ctx, name, mf); err != nil {
		return nil, err
	}
	return mf, nil
}

func CreateMediaFile(ctx context.Context, name string, spec core.MediaFileSpec) (*core.MediaFile, error) {
	mf := core.NewMediaFile(name)
	mf.Spec = spec
	if err := ExtClient.Create(ctx, mf); err != nil {
		return nil, err
	}
	return mf, nil
}

func ListSnapshots(ctx context.Context, opts resource.ListOptions) ([]content.Snapshot, error) {
	gvk := resource.GroupVersionKind{
		Group:   content.SnapshotGroup,
		Version: content.SnapshotVersion,
		Kind:    content.SnapshotKind,
	}
	exts, err := ExtClient.List(ctx, gvk, opts)
	if err != nil {
		return nil, err
	}
	snapshots := make([]content.Snapshot, 0, len(exts))
	for _, ext := range exts {
		if s, ok := ext.(*content.Snapshot); ok {
			snapshots = append(snapshots, *s)
		}
	}
	return snapshots, nil
}

func GetSnapshot(ctx context.Context, name string) (*content.Snapshot, error) {
	snap := content.NewSnapshot(name)
	if err := ExtClient.Get(ctx, name, snap); err != nil {
		return nil, err
	}
	return snap, nil
}

func CreateSnapshot(ctx context.Context, name string, spec content.SnapshotSpec) (*content.Snapshot, error) {
	snap := content.NewSnapshot(name)
	snap.Spec = spec
	if err := ExtClient.Create(ctx, snap); err != nil {
		return nil, err
	}
	return snap, nil
}
