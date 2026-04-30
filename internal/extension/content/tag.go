package content

import (
	"encoding/json"

	"openolah/internal/extension/resource"
)

const (
	TagGroup    = "content.halo.run"
	TagVersion  = "v1alpha1"
	TagKind     = "Tag"
	TagPlural   = "tags"
	TagSingular = "tag"
)

type Tag struct {
	resource.BaseExtension `json:",inline"`
	Spec   TagSpec   `json:"spec"`
	Status TagStatus `json:"status,omitempty"`
}

func (t *Tag) DeepCopy() resource.Extension {
	data, _ := json.Marshal(t)
	copy := &Tag{}
	json.Unmarshal(data, copy)
	return copy
}

type TagSpec struct {
	DisplayName string `json:"displayName"`
	Slug        string `json:"slug"`
	Color       string `json:"color,omitempty"`
	Cover       string `json:"cover,omitempty"`
}

type TagStatus struct {
	Permalink        string `json:"permalink,omitempty"`
	PostCount        int64  `json:"postCount,omitempty"`
	VisiblePostCount int64  `json:"visiblePostCount,omitempty"`
}

func NewTag(name string) *Tag {
	return &Tag{
		BaseExtension: resource.BaseExtension{
			APIVersion: TagGroup + "/" + TagVersion,
			Kind:       TagKind,
			Metadata: &resource.ObjectMeta{
				Name:   name,
				Labels: make(map[string]string),
			},
		},
	}
}

func (t *Tag) Name() string {
	return t.Spec.DisplayName
}

func (t *Tag) Slug() string {
	return t.Spec.Slug
}
