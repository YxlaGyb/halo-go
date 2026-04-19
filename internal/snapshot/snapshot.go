package snapshot

import (
	"time"

	"gorm.io/gorm"
)

type SubjectRef struct {
	Group    string `json:"group"`
	Version  string `json:"version"`
	Kind     string `json:"kind"`
	Name     string `json:"name"`
}

type RawType string

const (
	RawTypeHTML    RawType = "HTML"
	RawTypeMarkdown RawType = "Markdown"
)

type Snapshot struct {
	ID            uint       `gorm:"primaryKey" json:"id"`
	SubjectRef    SubjectRef `gorm:"embedded;embeddedPrefix:subject_" json:"subject_ref"`
	RawType       RawType    `gorm:"size:20" json:"raw_type"`
	RawPatch      string     `gorm:"type:text" json:"raw_patch"`
	ContentPatch  string     `gorm:"type:text" json:"content_patch"`
	Owner         uint       `json:"owner"`
	LastModifyTime time.Time  `json:"last_modify_time"`
	CreatedAt     time.Time  `json:"created_at"`
	UpdatedAt     time.Time  `json:"updated_at"`
}

func (Snapshot) TableName() string {
	return "snapshots"
}

func (s *Snapshot) BeforeCreate(tx *gorm.DB) error {
	if s.LastModifyTime.IsZero() {
		s.LastModifyTime = time.Now()
	}
	return nil
}
