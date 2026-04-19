package content

import (
	"encoding/json"
	"time"

	"openolah/internal/extension/resource"
)

const (
	CommentGroup    = "content.halo.run"
	CommentVersion  = "v1alpha1"
	CommentKind     = "Comment"
	CommentPlural   = "comments"
	CommentSingular = "comment"
)

type Comment struct {
	resource.BaseExtension `json:",inline"`
	Spec   CommentSpec   `json:"spec"`
	Status CommentStatus `json:"status,omitempty"`
}

func (c *Comment) DeepCopy() resource.Extension {
	data, _ := json.Marshal(c)
	copy := &Comment{}
	json.Unmarshal(data, copy)
	return copy
}

type CommentSpec struct {
	Raw           string        `json:"raw"`
	Content       string        `json:"content"`
	Owner         CommentOwner  `json:"owner"`
	User          string        `json:"user,omitempty"`
	SubjectRef    SubjectRef    `json:"subjectRef"`
	Top           bool          `json:"top"`
	AllowNotification bool      `json:"allowNotification"`
	Approved      bool          `json:"approved"`
	LastReadTime  *time.Time    `json:"lastReadTime,omitempty"`
}

type CommentOwner struct {
	Kind        string `json:"kind"`
	Name        string `json:"name"`
	DisplayName string `json:"displayName"`
	Avatar      string `json:"avatar,omitempty"`
	Email       string `json:"email,omitempty"`
}

type SubjectRef struct {
	Group string `json:"group,omitempty"`
	Kind  string `json:"kind"`
	Name  string `json:"name"`
}

type CommentStatus struct {
	Phase          string     `json:"phase,omitempty"`
	Conditions     []Condition `json:"conditions,omitempty"`
	ReplyCount     int        `json:"replyCount,omitempty"`
	LastReplyTime  *time.Time `json:"lastReplyTime,omitempty"`
	UnreadReplyCount int      `json:"unreadReplyCount,omitempty"`
}

func NewComment(name string) *Comment {
	return &Comment{
		BaseExtension: resource.BaseExtension{
			APIVersion: CommentGroup + "/" + CommentVersion,
			Kind:       CommentKind,
			Metadata: &resource.ObjectMeta{
				Name:   name,
				Labels: make(map[string]string),
			},
		},
	}
}

const (
	CommentPhaseApproved   = "APPROVED"
	CommentPhasePending    = "PENDING"
	CommentPhaseSpam       = "SPAM"
	CommentLabelHidden     = "content.halo.run/hidden"
	CommentLabelLastReadTime = "content.halo.run/last-read-time"
)
