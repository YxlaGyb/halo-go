package models

import (
	"time"

	"gorm.io/gorm"
)

type CommentStatus string

const (
	CommentStatusPending  CommentStatus = "PENDING"
	CommentStatusApproved CommentStatus = "APPROVED"
	CommentStatusRejected CommentStatus = "REJECTED"
	CommentStatusSpam     CommentStatus = "SPAM"
)

type Comment struct {
	ID        uint           `gorm:"primaryKey" json:"id"`
	PostID    uint           `gorm:"index" json:"post_id"`
	ParentID  *uint          `gorm:"index" json:"parent_id"`
	UserID    uint           `json:"user_id"`
	Author    string         `gorm:"size:50" json:"author"`
	Email     string         `gorm:"size:128" json:"email"`
	Content   string         `gorm:"type:text" json:"content"`
	Status    CommentStatus  `gorm:"size:50;default:'PENDING'" json:"status"`
	IP        string         `gorm:"size:45" json:"ip"`
	UserAgent string         `gorm:"size:500" json:"user_agent"`
	CreatedAt time.Time      `json:"created_at"`
	UpdatedAt time.Time      `json:"updated_at"`
	DeletedAt gorm.DeletedAt `gorm:"index" json:"-"`
}

func (Comment) TableName() string {
	return "comments"
}

type Reply struct {
	ID        uint           `gorm:"primaryKey" json:"id"`
	CommentID uint           `gorm:"index" json:"comment_id"`
	UserID    uint           `json:"user_id"`
	Author    string         `gorm:"size:50" json:"author"`
	Email     string         `gorm:"size:128" json:"email"`
	Content   string         `gorm:"type:text" json:"content"`
	Status    CommentStatus  `gorm:"size:50;default:'PENDING'" json:"status"`
	CreatedAt time.Time      `json:"created_at"`
	UpdatedAt time.Time      `json:"updated_at"`
	DeletedAt gorm.DeletedAt `gorm:"index" json:"-"`
}

func (Reply) TableName() string {
	return "comment_replies"
}
