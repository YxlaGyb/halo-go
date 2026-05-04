package resource

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"gorm.io/gorm"
)

type ExtensionStoreRecord struct {
	Name              string    `gorm:"primaryKey;size:255"`
	Data              []byte    `gorm:"type:jsonb"`
	Version           int64     `gorm:"version"`
	CreationTimestamp time.Time `gorm:"autoCreateTime"`
}

func (ExtensionStoreRecord) TableName() string {
	return "extension_resources"
}

type ExtensionStore interface {
	Create(ctx context.Context, ext Extension) error
	Get(ctx context.Context, name string, gvk GroupVersionKind, dest Extension) error
	List(ctx context.Context, gvk GroupVersionKind, opts ListOptions) ([]Extension, error)
	Count(ctx context.Context, gvk GroupVersionKind, opts ListOptions) (int64, error)
	Update(ctx context.Context, ext Extension) error
	Delete(ctx context.Context, name string, gvk GroupVersionKind) error
	WithTx(tx *gorm.DB) ExtensionStore
}

type ListOptions struct {
	Page     int
	PageSize int
	Labels   map[string]string
	SortBy   string
	SortDesc bool
}

type PostgresExtensionStore struct {
	db     *gorm.DB
	scheme *SchemeManager
}

func NewPostgresExtensionStore(db *gorm.DB, scheme *SchemeManager) *PostgresExtensionStore {
	return &PostgresExtensionStore{
		db:     db,
		scheme: scheme,
	}
}

func (s *PostgresExtensionStore) Create(ctx context.Context, ext Extension) error {
	meta := ext.GetMetadata()
	if meta.Name == "" {
		return fmt.Errorf("extension name is required")
	}

	meta.CreationTimestamp = time.Now()
	meta.Version = 1

	data, err := json.Marshal(ext)
	if err != nil {
		return fmt.Errorf("failed to marshal extension: %w", err)
	}

	record := &ExtensionStoreRecord{
		Name:              s.buildKey(ext),
		Data:              data,
		Version:           meta.Version,
		CreationTimestamp: meta.CreationTimestamp,
	}

	if err := s.db.WithContext(ctx).Create(record).Error; err != nil {
		return fmt.Errorf("failed to create extension: %w", err)
	}

	return nil
}

func (s *PostgresExtensionStore) Get(ctx context.Context, name string, gvk GroupVersionKind, dest Extension) error {
	key := s.buildKeyFromParts(gvk, name)
	var record ExtensionStoreRecord
	if err := s.db.WithContext(ctx).Where("name = ?", key).First(&record).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return fmt.Errorf("extension %s not found", key)
		}
		return fmt.Errorf("failed to get extension: %w", err)
	}

	if err := json.Unmarshal(record.Data, dest); err != nil {
		return fmt.Errorf("failed to unmarshal extension: %w", err)
	}

	dest.GetMetadata().Version = record.Version
	return nil
}

func (s *PostgresExtensionStore) Count(ctx context.Context, gvk GroupVersionKind, opts ListOptions) (int64, error) {
	prefix := s.buildPrefix(gvk)
	query := s.db.WithContext(ctx).Model(&ExtensionStoreRecord{}).
		Where("name LIKE ?", prefix+"%")

	if len(opts.Labels) > 0 {
		for k, v := range opts.Labels {
			query = query.Where("data->'metadata'->'labels'->>? = ?", k, v)
		}
	}

	var total int64
	if err := query.Count(&total).Error; err != nil {
		return 0, fmt.Errorf("failed to count extensions: %w", err)
	}
	return total, nil
}

func (s *PostgresExtensionStore) List(ctx context.Context, gvk GroupVersionKind, opts ListOptions) ([]Extension, error) {
	prefix := s.buildPrefix(gvk)
	query := s.db.WithContext(ctx).Model(&ExtensionStoreRecord{}).
		Where("name LIKE ?", prefix+"%")

	if len(opts.Labels) > 0 {
		for k, v := range opts.Labels {
			query = query.Where("data->'metadata'->'labels'->>? = ?", k, v)
		}
	}

	if opts.SortBy != "" {
		order := opts.SortBy
		if order == "creationTimestamp" {
			order = "creation_timestamp"
		}
		if opts.SortDesc {
			order += " DESC"
		}
		query = query.Order(order)
	}

	if opts.PageSize > 0 {
		offset := (opts.Page - 1) * opts.PageSize
		query = query.Offset(offset).Limit(opts.PageSize)
	}

	var records []ExtensionStoreRecord
	if err := query.Find(&records).Error; err != nil {
		return nil, fmt.Errorf("failed to list extensions: %w", err)
	}

	scheme, ok := s.scheme.Get(gvk)
	if !ok {
		return nil, fmt.Errorf("scheme for %s not found", gvk)
	}

	extensions := make([]Extension, 0, len(records))
	for _, record := range records {
		ext, err := scheme.NewInstance()
		if err != nil {
			continue
		}
		if err := json.Unmarshal(record.Data, ext); err != nil {
			continue
		}
		ext.GetMetadata().Version = record.Version
		extensions = append(extensions, ext)
	}

	return extensions, nil
}

func (s *PostgresExtensionStore) Update(ctx context.Context, ext Extension) error {
	meta := ext.GetMetadata()
	if meta.Name == "" {
		return fmt.Errorf("extension name is required")
	}

	key := s.buildKey(ext)

	var existing ExtensionStoreRecord
	if err := s.db.WithContext(ctx).Where("name = ?", key).First(&existing).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return fmt.Errorf("extension %s not found", key)
		}
		return fmt.Errorf("failed to get extension: %w", err)
	}

	if existing.Version != meta.Version {
		return fmt.Errorf("optimistic lock conflict: expected version %d, got %d", existing.Version, meta.Version)
	}

	meta.Version++
	data, err := json.Marshal(ext)
	if err != nil {
		return fmt.Errorf("failed to marshal extension: %w", err)
	}

	updates := map[string]interface{}{
		"data":    data,
		"version": meta.Version,
	}

	if err := s.db.WithContext(ctx).Model(&ExtensionStoreRecord{}).
		Where("name = ? AND version = ?", key, existing.Version).
		Updates(updates).Error; err != nil {
		return fmt.Errorf("failed to update extension: %w", err)
	}

	return nil
}

func (s *PostgresExtensionStore) Delete(ctx context.Context, name string, gvk GroupVersionKind) error {
	key := s.buildKeyFromParts(gvk, name)
	result := s.db.WithContext(ctx).Where("name = ?", key).Delete(&ExtensionStoreRecord{})
	if result.Error != nil {
		return fmt.Errorf("failed to delete extension: %w", result.Error)
	}
	if result.RowsAffected == 0 {
		return fmt.Errorf("extension %s not found", key)
	}
	return nil
}

func (s *PostgresExtensionStore) WithTx(tx *gorm.DB) ExtensionStore {
	return &PostgresExtensionStore{
		db:     tx,
		scheme: s.scheme,
	}
}

func (s *PostgresExtensionStore) buildKey(ext Extension) string {
	meta := ext.GetMetadata()
	apiVersion := ext.GetAPIVersion()
	kind := ext.GetKind()
	return s.buildKeyFromPartsString(apiVersion, kind, meta.Name)
}

func (s *PostgresExtensionStore) buildKeyFromParts(gvk GroupVersionKind, name string) string {
	// 构建 APIVersion：如果有 Group，则为 group/version，否则为 version
	apiVersion := gvk.Version
	if gvk.Group != "" {
		apiVersion = gvk.Group + "/" + gvk.Version
	}
	return fmt.Sprintf("%s/%s/%s", apiVersion, gvk.Kind, name)
}

func (s *PostgresExtensionStore) buildKeyFromPartsString(apiVersion, kind, name string) string {
	return fmt.Sprintf("%s/%s/%s", apiVersion, kind, name)
}

func (s *PostgresExtensionStore) buildPrefix(gvk GroupVersionKind) string {
	// 构建 APIVersion：如果有 Group，则为 group/version，否则为 version
	apiVersion := gvk.Version
	if gvk.Group != "" {
		apiVersion = gvk.Group + "/" + gvk.Version
	}
	return fmt.Sprintf("%s/%s/", apiVersion, gvk.Kind)
}
