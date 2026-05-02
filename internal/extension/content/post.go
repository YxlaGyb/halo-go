package content

import (
	"encoding/json"
	"time"

	"openolah/internal/extension/resource"
)

const (
	PostGroup    = "content.halo.run"
	PostVersion  = "v1alpha1"
	PostKind     = "Post"
	PostPlural   = "posts"
	PostSingular = "post"

	PostLabelPublished         = "content.halo.run/published"
	PostLabelDeleted           = "content.halo.run/deleted"
	PostLabelOwner             = "content.halo.run/owner"
	PostLabelVisible           = "content.halo.run/visible"
	PostLabelPreferredEditor   = "content.halo.run/preferred-editor"
	PostLabelArchiveYear       = "content.halo.run/archive-year"
	PostLabelArchiveMonth      = "content.halo.run/archive-month"
	PostLabelArchiveDay        = "content.halo.run/archive-day"
	PostLabelSchedulingPublish = "content.halo.run/scheduling-publish"
)

type Post struct {
	resource.BaseExtension `json:",inline"`
	Spec                   PostSpec   `json:"spec"`
	Status                 PostStatus `json:"status,omitempty"`
	tplContent             string
	tplWordCount           int
	tplReadTime            int
}

func (p *Post) DeepCopy() resource.Extension {
	data, _ := json.Marshal(p)
	copy := &Post{}
	json.Unmarshal(data, copy)
	return copy
}

type PostSpec struct {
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
	Categories      []string            `json:"categories,omitempty"`
	Tags            []string            `json:"tags,omitempty"`
	HtmlMetas       []map[string]string `json:"htmlMetas,omitempty"`
}

type PostStatus struct {
	Phase           string      `json:"phase,omitempty"`
	Conditions      []Condition `json:"conditions,omitempty"`
	Permalink       string      `json:"permalink,omitempty"`
	Excerpt         string      `json:"excerpt,omitempty"`
	InProgress      bool        `json:"inProgress,omitempty"`
	CommentsCount   int         `json:"commentsCount,omitempty"`
	Contributors    []string    `json:"contributors,omitempty"`
	HideFromList    bool        `json:"hideFromList,omitempty"`
	LastModifyTime  *time.Time  `json:"lastModifyTime,omitempty"`
	ObservedVersion int64       `json:"observedVersion,omitempty"`
	Stats           *PostStats  `json:"stats,omitempty"`
}

type PostStats struct {
	Visit   int `json:"visit,omitempty"`
	Upvote  int `json:"upvote,omitempty"`
	Comment int `json:"comment,omitempty"`
}

type PostExcerpt struct {
	AutoGenerate bool   `json:"autoGenerate"`
	Raw          string `json:"raw,omitempty"`
}

type Condition struct {
	Type               string    `json:"type"`
	Status             string    `json:"status"`
	LastTransitionTime time.Time `json:"lastTransitionTime"`
	Reason             string    `json:"reason,omitempty"`
	Message            string    `json:"message,omitempty"`
}

type VisibleEnum string

const (
	VisiblePublic   VisibleEnum = "PUBLIC"
	VisibleInternal VisibleEnum = "INTERNAL"
	VisiblePrivate  VisibleEnum = "PRIVATE"
)

type PostPhase string

const (
	PostPhaseDraft           PostPhase = "DRAFT"
	PostPhasePendingApproval PostPhase = "PENDING_APPROVAL"
	PostPhasePublished       PostPhase = "PUBLISHED"
	PostPhaseFailed          PostPhase = "FAILED"
)

func NewPost(name string) *Post {
	return &Post{
		BaseExtension: resource.BaseExtension{
			APIVersion: PostGroup + "/" + PostVersion,
			Kind:       PostKind,
			Metadata: &resource.ObjectMeta{
				Name:   name,
				Labels: make(map[string]string),
			},
		},
		Spec: PostSpec{
			Visible:      VisiblePublic,
			AllowComment: true,
			Excerpt: PostExcerpt{
				AutoGenerate: true,
			},
		},
	}
}

func (p *Post) IsDeleted() bool {
	if p.Spec.Deleted {
		return true
	}
	return p.Metadata.DeletionTimestamp != nil
}

func (p *Post) IsPublished() bool {
	labels := p.Metadata.GetLabels()
	if val, ok := labels[PostLabelPublished]; ok {
		return val == "true"
	}
	return false
}

func (p *Post) SetPublished(published bool) {
	labels := p.Metadata.GetLabels()
	if published {
		labels[PostLabelPublished] = "true"
	} else {
		delete(labels, PostLabelPublished)
	}
}

func (p *Post) IsRecycled() bool {
	labels := p.Metadata.GetLabels()
	if val, ok := labels[PostLabelDeleted]; ok {
		return val == "true"
	}
	return false
}

func (p *Post) SetRecycled(recycled bool) {
	labels := p.Metadata.GetLabels()
	if recycled {
		labels[PostLabelDeleted] = "true"
	} else {
		labels[PostLabelDeleted] = "false"
	}
}

func (p *Post) GetOwner() string {
	if p.Spec.Owner != "" {
		return p.Spec.Owner
	}
	labels := p.Metadata.GetLabels()
	return labels[PostLabelOwner]
}

func (p *Post) SetOwner(owner string) {
	p.Spec.Owner = owner
	labels := p.Metadata.GetLabels()
	labels[PostLabelOwner] = owner
}

func (p *Post) GetStatusOrDefault() *PostStatus {
	if p.Status.Conditions == nil {
		p.Status.Conditions = []Condition{}
	}
	return &p.Status
}

func (p *Post) Slug() string {
	return p.Spec.Slug
}

func (p *Post) Title() string {
	return p.Spec.Title
}

func (p *Post) Summary() string {
	if p.Status.Excerpt != "" {
		return p.Status.Excerpt
	}
	return p.Spec.Excerpt.Raw
}

func (p *Post) Author() string {
	return p.Spec.Owner
}

func (p *Post) CreatedAt() time.Time {
	return p.Metadata.CreationTimestamp
}

func (p *Post) Content() string {
	return p.tplContent
}

func (p *Post) SetContent(content string) {
	p.tplContent = content
}

func (p *Post) Categories() []string {
	if p.Spec.Categories == nil {
		return []string{}
	}
	return p.Spec.Categories
}

func (p *Post) Tags() []string {
	if p.Spec.Tags == nil {
		return []string{}
	}
	return p.Spec.Tags
}

func (p *Post) AddCondition(cond Condition) {
	_ = p.GetStatusOrDefault()
	cond.LastTransitionTime = time.Now()
	p.Status.Conditions = append(p.Status.Conditions, cond)
}

func (p *Post) WordCount() int {
	return p.tplWordCount
}

func (p *Post) SetWordCount(count int) {
	p.tplWordCount = count
}

func (p *Post) ReadTime() int {
	return p.tplReadTime
}

func (p *Post) SetReadTime(time int) {
	p.tplReadTime = time
}
