package extension

import (
	"time"
)

type Extension interface {
	GetName() string
	GetVersion() string
	GetCreatedAt() time.Time
	GetUpdatedAt() time.Time
	GetLabels() map[string]string
	GetAnnotations() map[string]string
}

type Metadata struct {
	Name        string            `json:"name"`
	Version     string            `json:"version"`
	Labels      map[string]string `json:"labels"`
	Annotations map[string]string `json:"annotations"`
	CreatedAt   time.Time         `json:"created_at"`
	UpdatedAt   time.Time         `json:"updated_at"`
}

func (m *Metadata) GetName() string {
	return m.Name
}

func (m *Metadata) GetVersion() string {
	return m.Version
}

func (m *Metadata) GetCreatedAt() time.Time {
	return m.CreatedAt
}

func (m *Metadata) GetUpdatedAt() time.Time {
	return m.UpdatedAt
}

func (m *Metadata) GetLabels() map[string]string {
	return m.Labels
}

func (m *Metadata) GetAnnotations() map[string]string {
	return m.Annotations
}
