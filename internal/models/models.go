package models

import (
	"encoding/json"
	"time"
)

type User struct {
	ID          uint      `gorm:"primaryKey" json:"id"`
	Username    string    `gorm:"size:50;uniqueIndex" json:"username"`
	Email       string    `gorm:"size:128;uniqueIndex" json:"email"`
	Password    string    `gorm:"size:128" json:"-"`
	Nickname    string    `gorm:"size:50" json:"nickname"`
	Avatar      string    `gorm:"size:1024" json:"avatar"`
	Role        string    `gorm:"size:20;default:'author'" json:"role"`
	Description string    `gorm:"type:text" json:"description"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

type Category struct {
	ID          uint      `gorm:"primaryKey" json:"id"`
	Name        string    `gorm:"size:50;uniqueIndex" json:"name"`
	Slug        string    `gorm:"size:256;uniqueIndex" json:"slug"`
	Description string    `gorm:"type:text" json:"description"`
	ParentID    *uint     `json:"parent_id"`
	Thumbnail   string    `gorm:"size:1024" json:"thumbnail"`
	Priority    int       `gorm:"default:0" json:"priority"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

type Tag struct {
	ID          uint      `gorm:"primaryKey" json:"id"`
	Name        string    `gorm:"size:50;uniqueIndex" json:"name"`
	Slug        string    `gorm:"size:256;uniqueIndex" json:"slug"`
	Color       string    `gorm:"size:50" json:"color"`
	Thumbnail   string    `gorm:"size:1024" json:"thumbnail"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

type Post struct {
	ID              uint       `gorm:"primaryKey" json:"id"`
	Title           string     `gorm:"size:100" json:"title"`
	Slug            string     `gorm:"size:256;uniqueIndex" json:"slug"`
	Content         string     `gorm:"type:text" json:"content"`
	Status          string     `gorm:"size:50;default:'DRAFT'" json:"status"`
	WordCount       int        `gorm:"default:0" json:"word_count"`
	IsTop           bool       `gorm:"default:false" json:"is_top"`
	UserID          uint       `json:"user_id"`
	User            User       `gorm:"foreignKey:UserID" json:"user"`
	Thumbnail       string     `gorm:"size:1024" json:"thumbnail"`
	Summary         string     `gorm:"size:500" json:"summary"`
	Visits          int64      `gorm:"default:0" json:"visits"`
	HeadSnapshotID  *uint      `json:"head_snapshot_id"`
	BaseSnapshotID  *uint      `json:"base_snapshot_id"`
	ReleaseSnapshotID *uint    `json:"release_snapshot_id"`
	Deleted         bool       `gorm:"default:false" json:"deleted"`
	CreatedAt       time.Time  `json:"created_at"`
	UpdatedAt       time.Time  `json:"updated_at"`
	Categories      []Category `gorm:"many2many:post_categories;" json:"categories"`
	Tags            []Tag      `gorm:"many2many:post_tags;" json:"tags"`
}

type Page struct {
	ID                uint      `gorm:"primaryKey" json:"id"`
	Version           int       `gorm:"default:1" json:"version"`
	Title             string    `gorm:"size:100" json:"title"`
	Slug              string    `gorm:"size:256;uniqueIndex" json:"slug"`
	Content           string    `gorm:"type:text" json:"content"`
	Status            string    `gorm:"size:50;default:'DRAFT'" json:"status"`
	Visible           string    `gorm:"size:20;default:'PUBLIC'" json:"visible"`
	UserID            uint      `json:"user_id"`
	Thumbnail         string    `gorm:"size:1024" json:"thumbnail"`
	Visits            int64     `gorm:"default:0" json:"visits"`
	HeadSnapshotID    *uint     `json:"head_snapshot_id"`
	BaseSnapshotID    *uint     `json:"base_snapshot_id"`
	ReleaseSnapshotID *uint     `json:"release_snapshot_id"`
	CreatedAt         time.Time `json:"created_at"`
	UpdatedAt         time.Time `json:"updated_at"`
}

type MediaFile struct {
	ID          uint      `gorm:"primaryKey" json:"id"`
	Name        string    `gorm:"size:255" json:"name"`
	Path        string    `gorm:"size:1024" json:"path"`
	FileType    string    `gorm:"size:50" json:"file_type"`
	Size        int64     `json:"size"`
	Width       int       `json:"width"`
	Height      int       `json:"height"`
	StorageType string    `gorm:"size:50" json:"storage_type"`
	UserID      uint      `json:"user_id"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

type PostCategory struct {
	ID         uint `gorm:"primaryKey" json:"id"`
	PostID     uint `gorm:"index" json:"post_id"`
	CategoryID uint `gorm:"index" json:"category_id"`
}

type PostTag struct {
	ID     uint `gorm:"primaryKey" json:"id"`
	PostID uint `gorm:"index" json:"post_id"`
	TagID  uint `gorm:"index" json:"tag_id"`
}

type Setting struct {
	ID        uint      `gorm:"primaryKey" json:"id"`
	Key       string    `gorm:"size:100;uniqueIndex" json:"key"`
	Value     string    `gorm:"type:text" json:"value"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

type TargetRefKind string

const (
	TargetRefKindPost     TargetRefKind = "Post"
	TargetRefKindPage     TargetRefKind = "Page"
	TargetRefKindCategory TargetRefKind = "Category"
	TargetRefKindTag      TargetRefKind = "Tag"
)

type TargetRef struct {
	Kind TargetRefKind `gorm:"size:50" json:"kind"`
	Name string        `gorm:"size:255" json:"name"`
}

type Menu struct {
	ID        uint         `gorm:"primaryKey" json:"id"`
	Name      string       `gorm:"size:100;uniqueIndex" json:"name"`
	Slug      string       `gorm:"size:100;uniqueIndex" json:"slug"`
	CreatedAt time.Time    `json:"created_at"`
	UpdatedAt time.Time    `json:"updated_at"`
	Items     []MenuItem   `gorm:"foreignKey:MenuID" json:"items"`
}

type MenuItem struct {
	ID         uint         `gorm:"primaryKey" json:"id"`
	MenuID     uint         `gorm:"index" json:"menu_id"`
	Name       string       `gorm:"size:100" json:"name"`
	URL        string       `gorm:"size:1024" json:"url"`
	Priority   int          `gorm:"default:0" json:"priority"`
	ParentID   *uint        `gorm:"index" json:"parent_id"`
	TargetRef  *TargetRef   `gorm:"embedded;embeddedPrefix:target_ref_" json:"target_ref,omitempty"`
	CreatedAt  time.Time    `json:"created_at"`
	UpdatedAt  time.Time    `json:"updated_at"`
	Children   []MenuItem   `gorm:"foreignKey:ParentID" json:"children,omitempty"`
}

type Comment struct {
	ID        uint      `gorm:"primaryKey" json:"id"`
	PostID    uint      `gorm:"index" json:"post_id"`
	Content   string    `gorm:"type:text" json:"content"`
	Author    string    `gorm:"size:50" json:"author"`
	Email     string    `gorm:"size:128" json:"email"`
	URL       string    `gorm:"size:512" json:"url"`
	Status    string    `gorm:"size:20;default:'PENDING'" json:"status"`
	ParentID  *uint     `gorm:"index" json:"parent_id"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

type Role struct {
	ID          uint      `gorm:"primaryKey" json:"id"`
	Name        string    `gorm:"size:50;uniqueIndex" json:"name"`
	Description string    `gorm:"size:255" json:"description"`
	Permissions string    `gorm:"type:json" json:"permissions"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

type RoleBinding struct {
	ID        uint      `gorm:"primaryKey" json:"id"`
	Name      string    `gorm:"size:50;uniqueIndex" json:"name"`
	RoleID    uint      `gorm:"index" json:"role_id"`
	UserID    uint      `gorm:"index" json:"user_id"`
	UserType  string    `gorm:"size:20;default:'user'" json:"user_type"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

type ConfigMap struct {
	ID        uint            `gorm:"primaryKey" json:"id"`
	Name      string          `gorm:"size:255;uniqueIndex" json:"name"`
	Labels    map[string]string `gorm:"type:json" json:"labels"`
	Data      map[string]string `gorm:"type:json" json:"data"`
	CreatedAt time.Time        `json:"created_at"`
	UpdatedAt time.Time        `json:"updated_at"`
}

type Secret struct {
	ID        uint            `gorm:"primaryKey" json:"id"`
	Name      string          `gorm:"size:255;uniqueIndex" json:"name"`
	Labels    map[string]string `gorm:"type:json" json:"labels"`
	Data      string          `gorm:"type:text" json:"data"`
	Type      string          `gorm:"size:50" json:"type"`
	CreatedAt time.Time        `json:"created_at"`
	UpdatedAt time.Time        `json:"updated_at"`
}

type AnnotationSetting struct {
	ID          uint              `gorm:"primaryKey" json:"id"`
	Name        string            `gorm:"size:255;uniqueIndex" json:"name"`
	Labels      map[string]string `gorm:"type:json" json:"labels"`
	Annotations map[string]string `gorm:"type:json" json:"annotations"`
	CreatedAt   time.Time         `json:"created_at"`
	UpdatedAt   time.Time         `json:"updated_at"`
}

type Counter struct {
	ID            uint      `gorm:"primaryKey" json:"id"`
	Kind          string    `gorm:"size:50" json:"kind"`
	Name          string    `gorm:"size:255" json:"name"`
	Visits        int64     `gorm:"default:0" json:"visits"`
	Likes         int64     `gorm:"default:0" json:"likes"`
	CreatedAt     time.Time `json:"created_at"`
	UpdatedAt     time.Time `json:"updated_at"`
}

type AuthProvider struct {
	ID          uint      `gorm:"primaryKey" json:"id"`
	Name        string    `gorm:"size:50;uniqueIndex" json:"name"`
	DisplayName string   `gorm:"size:100" json:"display_name"`
	Enabled     bool      `gorm:"default:true" json:"enabled"`
	Config      string    `gorm:"type:text" json:"config"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

func (r Role) GetPermissions() []string {
	var perms []string
	json.Unmarshal([]byte(r.Permissions), &perms)
	return perms
}
