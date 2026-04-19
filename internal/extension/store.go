package extension

import (
	"context"
	"time"

	"gorm.io/gorm"
)

const (
	EventTypeCreated  string = "extension.created"
	EventTypeUpdated  string = "extension.updated"
	EventTypeDeleted  string = "extension.deleted"
	EventTypeEnabled  string = "extension.enabled"
	EventTypeDisabled string = "extension.disabled"
)

type ExtensionStore interface {
	Create(ctx context.Context, ext *ExtensionRecord) error
	GetByID(ctx context.Context, id uint) (*ExtensionRecord, error)
	GetByName(ctx context.Context, name string) (*ExtensionRecord, error)
	List(ctx context.Context, opts ListOptions) ([]ExtensionRecord, error)
	Update(ctx context.Context, ext *ExtensionRecord) error
	Delete(ctx context.Context, id uint) error
	WithTx(tx *gorm.DB) ExtensionStore
}

type ListOptions struct {
	Page     int
	PageSize int
	Labels   map[string]string
}

type ExtensionRecord struct {
	ID          uint                   `gorm:"primaryKey" json:"id"`
	Name        string                 `gorm:"size:100;uniqueIndex" json:"name"`
	Version     string                 `gorm:"size:50" json:"version"`
	Description string                 `gorm:"type:text" json:"description"`
	Source      string                 `gorm:"size:50" json:"source"`
	Enabled     bool                   `gorm:"default:false" json:"enabled"`
	Labels      map[string]string      `gorm:"serializer:json" json:"labels"`
	Annotations map[string]string      `gorm:"serializer:json" json:"annotations"`
	Config      map[string]interface{} `gorm:"serializer:json" json:"config"`
	CreatedAt   int64                  `json:"created_at"`
	UpdatedAt   int64                  `json:"updated_at"`
}

func (ExtensionRecord) TableName() string {
	return "extensions"
}

func (r *ExtensionRecord) GetName() string {
	return r.Name
}

func (r *ExtensionRecord) GetVersion() string {
	return r.Version
}

func (r *ExtensionRecord) GetLabels() map[string]string {
	return r.Labels
}

func (r *ExtensionRecord) GetAnnotations() map[string]string {
	return r.Annotations
}

func (r *ExtensionRecord) GetCreatedAt() time.Time {
	return time.UnixMilli(r.CreatedAt)
}

func (r *ExtensionRecord) GetUpdatedAt() time.Time {
	return time.UnixMilli(r.UpdatedAt)
}
