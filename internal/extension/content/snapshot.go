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
	SubjectRef      Ref        `json:"subjectRef,omitempty"`
	RawContent      string     `json:"rawContent,omitempty"`
	RawPatch        string     `json:"rawPatch,omitempty"`
	Content         string     `json:"content,omitempty"`
	ContentPatch    string     `json:"contentPatch,omitempty"`
	RawType         string     `json:"rawType,omitempty"`
	ParentSnapshot  string     `json:"parentSnapshotName,omitempty"`
	PublishTime     *time.Time `json:"publishTime,omitempty"`
	Owner           string     `json:"owner,omitempty"`
	Contributors    []string   `json:"contributors,omitempty"`
	LastModifyTime  *time.Time `json:"lastModifyTime,omitempty"`
}

type Ref struct {
	Group   string `json:"group,omitempty"`
	Version string `json:"version,omitempty"`
	Kind    string `json:"kind,omitempty"`
	Name    string `json:"name"`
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
