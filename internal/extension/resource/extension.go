package resource

import (
	"encoding/json"
	"time"
)

type Extension interface {
	GetAPIVersion() string
	GetKind() string
	GetMetadata() *ObjectMeta
	SetMetadata(meta *ObjectMeta)
	DeepCopy() Extension
}

type BaseExtension struct {
	APIVersion string      `json:"apiVersion"`
	Kind       string      `json:"kind"`
	Metadata   *ObjectMeta `json:"metadata"`
}

func (e *BaseExtension) GetAPIVersion() string {
	return e.APIVersion
}

func (e *BaseExtension) GetKind() string {
	return e.Kind
}

func (e *BaseExtension) GetMetadata() *ObjectMeta {
	if e.Metadata == nil {
		e.Metadata = &ObjectMeta{}
	}
	return e.Metadata
}

func (e *BaseExtension) SetMetadata(meta *ObjectMeta) {
	e.Metadata = meta
}

func (e *BaseExtension) DeepCopy() Extension {
	data, _ := json.Marshal(e)
	copy := &BaseExtension{}
	json.Unmarshal(data, copy)
	return copy
}

type ObjectMeta struct {
	Name              string            `json:"name"`
	GenerateName      string            `json:"generateName,omitempty"`
	Labels            map[string]string `json:"labels,omitempty"`
	Annotations       map[string]string `json:"annotations,omitempty"`
	Version           int64             `json:"version,omitempty"`
	CreationTimestamp time.Time         `json:"creationTimestamp"`
	DeletionTimestamp *time.Time        `json:"deletionTimestamp,omitempty"`
	Finalizers        []string          `json:"finalizers,omitempty"`
}

func (m *ObjectMeta) GetName() string {
	return m.Name
}

func (m *ObjectMeta) SetName(name string) {
	m.Name = name
}

func (m *ObjectMeta) GetLabels() map[string]string {
	if m.Labels == nil {
		m.Labels = make(map[string]string)
	}
	return m.Labels
}

func (m *ObjectMeta) GetAnnotations() map[string]string {
	if m.Annotations == nil {
		m.Annotations = make(map[string]string)
	}
	return m.Annotations
}

func (m *ObjectMeta) GetVersion() int64 {
	return m.Version
}

func (m *ObjectMeta) SetVersion(version int64) {
	m.Version = version
}

func (m *ObjectMeta) GetCreationTimestamp() time.Time {
	return m.CreationTimestamp
}

func (m *ObjectMeta) SetCreationTimestamp(t time.Time) {
	m.CreationTimestamp = t
}

func (m *ObjectMeta) GetDeletionTimestamp() *time.Time {
	return m.DeletionTimestamp
}

func (m *ObjectMeta) SetDeletionTimestamp(t *time.Time) {
	m.DeletionTimestamp = t
}

func (m *ObjectMeta) GetFinalizers() []string {
	if m.Finalizers == nil {
		m.Finalizers = []string{}
	}
	return m.Finalizers
}

func (m *ObjectMeta) AddFinalizer(finalizer string) {
	for _, f := range m.Finalizers {
		if f == finalizer {
			return
		}
	}
	m.Finalizers = append(m.Finalizers, finalizer)
}

func (m *ObjectMeta) RemoveFinalizer(finalizer string) {
	for i, f := range m.Finalizers {
		if f == finalizer {
			m.Finalizers = append(m.Finalizers[:i], m.Finalizers[i+1:]...)
			return
		}
	}
}
