package content

import (
	"encoding/json"
	"time"

	"openolah/internal/extension/resource"
)

const (
	SinglePageGroup    = "content.halo.run"
	SinglePageVersion  = "v1alpha1"
	SinglePageKind     = "SinglePage"
	SinglePagePlural   = "singlepages"
	SinglePageSingular = "singlepage"
)

type SinglePage struct {
	resource.BaseExtension `json:",inline"`
	Spec   SinglePageSpec   `json:"spec"`
	Status SinglePageStatus `json:"status,omitempty"`
	tplContent string
}

func (p *SinglePage) DeepCopy() resource.Extension {
	data, _ := json.Marshal(p)
	copy := &SinglePage{}
	json.Unmarshal(data, copy)
	return copy
}

type SinglePageSpec struct {
	Title           string              `json:"title"`
	Slug            string              `json:"slug"`
	ReleaseSnapshot string              `json:"releaseSnapshot,omitempty"`
	HeadSnapshot    string              `json:"headSnapshot,omitempty"`
	BaseSnapshot    string              `json:"baseSnapshot,omitempty"`
	Owner           string              `json:"owner,omitempty"`
	Template        string              `json:"template,omitempty"`
	Cover           string              `json:"cover,omitempty"`
	Deleted         bool                `json:"deleted"`
	Publish         bool                `json:"publish"`
	PublishTime     *time.Time          `json:"publishTime,omitempty"`
	Pinned          bool                `json:"pinned"`
	AllowComment    bool                `json:"allowComment"`
	Visible         VisibleEnum         `json:"visible"`
	Priority        int                 `json:"priority"`
	Excerpt         PostExcerpt         `json:"excerpt"`
	HtmlMetas       []map[string]string `json:"htmlMetas,omitempty"`
}

type SinglePageStatus struct {
	Phase           string      `json:"phase,omitempty"`
	Conditions      []Condition `json:"conditions,omitempty"`
	Permalink       string      `json:"permalink,omitempty"`
	Excerpt         string      `json:"excerpt,omitempty"`
	InProgress      bool        `json:"inProgress,omitempty"`
	CommentsCount   int         `json:"commentsCount,omitempty"`
	Contributors    []string    `json:"contributors,omitempty"`
	LastModifyTime  *time.Time  `json:"lastModifyTime,omitempty"`
	ObservedVersion int64       `json:"observedVersion,omitempty"`
}

func NewSinglePage(name string) *SinglePage {
	return &SinglePage{
		BaseExtension: resource.BaseExtension{
			APIVersion: SinglePageGroup + "/" + SinglePageVersion,
			Kind:       SinglePageKind,
			Metadata: &resource.ObjectMeta{
				Name:   name,
				Labels: make(map[string]string),
			},
		},
		Spec: SinglePageSpec{
			Visible:      VisiblePublic,
			AllowComment: true,
			Excerpt: PostExcerpt{
				AutoGenerate: true,
			},
		},
	}
}

func (p *SinglePage) IsDeleted() bool {
	if p.Spec.Deleted {
		return true
	}
	return p.Metadata.DeletionTimestamp != nil
}

func (p *SinglePage) IsPublished() bool {
	labels := p.Metadata.GetLabels()
	if val, ok := labels[PostLabelPublished]; ok {
		return val == "true"
	}
	return false
}

func (p *SinglePage) Title() string {
	return p.Spec.Title
}

func (p *SinglePage) Slug() string {
	return p.Spec.Slug
}

func (p *SinglePage) CreatedAt() time.Time {
	return p.Metadata.CreationTimestamp
}

func (p *SinglePage) Content() string {
	return p.tplContent
}

func (p *SinglePage) SetContent(content string) {
	p.tplContent = content
}
