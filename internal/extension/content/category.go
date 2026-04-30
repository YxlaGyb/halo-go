package content

import (
	"encoding/json"

	"openolah/internal/extension/resource"
)

const (
	CategoryGroup    = "content.halo.run"
	CategoryVersion  = "v1alpha1"
	CategoryKind     = "Category"
	CategoryPlural   = "categories"
	CategorySingular = "category"
)

type Category struct {
	resource.BaseExtension `json:",inline"`
	Spec   CategorySpec   `json:"spec"`
	Status CategoryStatus `json:"status,omitempty"`
}

func (c *Category) DeepCopy() resource.Extension {
	data, _ := json.Marshal(c)
	copy := &Category{}
	json.Unmarshal(data, copy)
	return copy
}

type CategorySpec struct {
	DisplayName  string `json:"displayName"`
	Slug         string `json:"slug"`
	Description  string `json:"description,omitempty"`
	Cover        string `json:"cover,omitempty"`
	Template     string `json:"template,omitempty"`
	Priority     int    `json:"priority"`
	ParentName   string `json:"parentName,omitempty"`
	HideFromList bool   `json:"hideFromList"`
	Children     []string `json:"children,omitempty"`
}

type CategoryStatus struct {
	Permalink       string `json:"permalink,omitempty"`
	PostCount       int64  `json:"postCount,omitempty"`
	VisiblePostCount int64 `json:"visiblePostCount,omitempty"`
}

func NewCategory(name string) *Category {
	return &Category{
		BaseExtension: resource.BaseExtension{
			APIVersion: CategoryGroup + "/" + CategoryVersion,
			Kind:       CategoryKind,
			Metadata: &resource.ObjectMeta{
				Name:   name,
				Labels: make(map[string]string),
			},
		},
	}
}

func (c *Category) GetStatusOrDefault() *CategoryStatus {
	return &c.Status
}

func (c *Category) Name() string {
	return c.Spec.DisplayName
}

func (c *Category) Description() string {
	return c.Spec.Description
}

func (c *Category) Slug() string {
	return c.Spec.Slug
}
