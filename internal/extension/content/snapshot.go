package content

import (
	"encoding/json"
	"time"

	"openolah/internal/extension/resource"
)

const (
	SnapshotGroup    = "content.halo.run"
	SnapshotVersion  = "v1alpha1"
	SnapshotKind     = "Snapshot"
	SnapshotPlural   = "snapshots"
	SnapshotSingular = "snapshot"
)

type Snapshot struct {
	resource.BaseExtension `json:",inline"`
	Spec SnapshotSpec `json:"spec"`
}

func (s *Snapshot) DeepCopy() resource.Extension {
	data, _ := json.Marshal(s)
	copy := &Snapshot{}
	json.Unmarshal(data, copy)
	return copy
}

type SnapshotSpec struct {
	RawContent   string    `json:"rawContent,omitempty"`
	Content      string    `json:"content,omitempty"`
	RawType      string    `json:"rawType,omitempty"`
	PublishTime  *time.Time `json:"publishTime,omitempty"`
	Owner        string    `json:"owner,omitempty"`
}

func NewSnapshot(name string) *Snapshot {
	return &Snapshot{
		BaseExtension: resource.BaseExtension{
			APIVersion: SnapshotGroup + "/" + SnapshotVersion,
			Kind:       SnapshotKind,
			Metadata: &resource.ObjectMeta{
				Name:   name,
				Labels: make(map[string]string),
			},
		},
	}
}
