package extension

import (
	"context"
	"fmt"
	"time"

	"gorm.io/gorm"
)

type PostgresStore struct {
	db    *gorm.DB
	event EventPublisher
}

func NewPostgresStore(db *gorm.DB, event EventPublisher) *PostgresStore {
	return &PostgresStore{
		db:    db,
		event: event,
	}
}

func (s *PostgresStore) Create(ctx context.Context, ext *ExtensionRecord) error {
	ext.CreatedAt = time.Now().UnixMilli()
	ext.UpdatedAt = time.Now().UnixMilli()

	if err := s.db.WithContext(ctx).Create(ext).Error; err != nil {
		return fmt.Errorf("failed to create extension: %w", err)
	}

	if s.event != nil {
		s.event.Publish(ctx, ExtensionEvent{
			Type:      EventTypeCreated,
			Extension: ext,
			Timestamp: time.Now(),
			Data:      map[string]interface{}{"id": ext.ID},
		})
	}

	return nil
}

func (s *PostgresStore) GetByID(ctx context.Context, id uint) (*ExtensionRecord, error) {
	var ext ExtensionRecord
	if err := s.db.WithContext(ctx).First(&ext, id).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, nil
		}
		return nil, fmt.Errorf("failed to get extension by id: %w", err)
	}
	return &ext, nil
}

func (s *PostgresStore) GetByName(ctx context.Context, name string) (*ExtensionRecord, error) {
	var ext ExtensionRecord
	if err := s.db.WithContext(ctx).Where("name = ?", name).First(&ext).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, nil
		}
		return nil, fmt.Errorf("failed to get extension by name: %w", err)
	}
	return &ext, nil
}

func (s *PostgresStore) List(ctx context.Context, opts ListOptions) ([]ExtensionRecord, error) {
	var extensions []ExtensionRecord
	query := s.db.WithContext(ctx).Model(&ExtensionRecord{})

	if len(opts.Labels) > 0 {
		for k, v := range opts.Labels {
			query = query.Where("labels -> ? = ?", k, v)
		}
	}

	offset := (opts.Page - 1) * opts.PageSize
	if err := query.Offset(offset).Limit(opts.PageSize).Find(&extensions).Error; err != nil {
		return nil, fmt.Errorf("failed to list extensions: %w", err)
	}

	return extensions, nil
}

func (s *PostgresStore) Update(ctx context.Context, ext *ExtensionRecord) error {
	ext.UpdatedAt = time.Now().UnixMilli()

	if err := s.db.WithContext(ctx).Save(ext).Error; err != nil {
		return fmt.Errorf("failed to update extension: %w", err)
	}

	if s.event != nil {
		s.event.Publish(ctx, ExtensionEvent{
			Type:      EventTypeUpdated,
			Extension: ext,
			Timestamp: time.Now(),
			Data:      map[string]interface{}{"id": ext.ID},
		})
	}

	return nil
}

func (s *PostgresStore) Delete(ctx context.Context, id uint) error {
	ext, err := s.GetByID(ctx, id)
	if err != nil {
		return err
	}
	if ext == nil {
		return nil
	}

	if err := s.db.WithContext(ctx).Delete(ext).Error; err != nil {
		return fmt.Errorf("failed to delete extension: %w", err)
	}

	if s.event != nil {
		s.event.Publish(ctx, ExtensionEvent{
			Type:      EventTypeDeleted,
			Extension: ext,
			Timestamp: time.Now(),
			Data:      map[string]interface{}{"id": id},
		})
	}

	return nil
}

func (s *PostgresStore) WithTx(tx *gorm.DB) ExtensionStore {
	if tx == nil {
		return s
	}
	return &PostgresStore{
		db:    tx,
		event: s.event,
	}
}

func (s *PostgresStore) Enable(ctx context.Context, id uint) error {
	ext, err := s.GetByID(ctx, id)
	if err != nil {
		return err
	}
	if ext == nil {
		return fmt.Errorf("extension not found")
	}

	ext.Enabled = true
	if err := s.db.WithContext(ctx).Save(ext).Error; err != nil {
		return fmt.Errorf("failed to enable extension: %w", err)
	}

	if s.event != nil {
		s.event.Publish(ctx, ExtensionEvent{
			Type:      EventTypeEnabled,
			Extension: ext,
			Timestamp: time.Now(),
			Data:      map[string]interface{}{"id": id},
		})
	}

	return nil
}

func (s *PostgresStore) Disable(ctx context.Context, id uint) error {
	ext, err := s.GetByID(ctx, id)
	if err != nil {
		return err
	}
	if ext == nil {
		return fmt.Errorf("extension not found")
	}

	ext.Enabled = false
	if err := s.db.WithContext(ctx).Save(ext).Error; err != nil {
		return fmt.Errorf("failed to disable extension: %w", err)
	}

	if s.event != nil {
		s.event.Publish(ctx, ExtensionEvent{
			Type:      EventTypeDisabled,
			Extension: ext,
			Timestamp: time.Now(),
			Data:      map[string]interface{}{"id": id},
		})
	}

	return nil
}
