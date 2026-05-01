package models

import "time"

type BackupData struct {
	Version     string           `json:"version"`
	Timestamp   time.Time        `json:"timestamp"`
	Users       []UserBackup     `json:"users"`
	Posts       []PostBackup     `json:"posts"`
	Pages       []PageBackup     `json:"pages"`
	Categories  []CategoryBackup `json:"categories"`
	Tags        []TagBackup      `json:"tags"`
	Menus       []MenuBackup     `json:"menus"`
	ConfigMaps  []ConfigMapBackup `json:"configMaps"`
}

type UserBackup struct {
	Name        string `json:"name"`
	DisplayName string `json:"displayName"`
	Email       string `json:"email"`
	Phone       string `json:"phone"`
	Avatar      string `json:"avatar"`
	Bio         string `json:"bio"`
	Disabled    bool   `json:"disabled"`
	CreatedAt   string `json:"createdAt"`
}

type PostBackup struct {
	Name            string   `json:"name"`
	Title           string   `json:"title"`
	Slug            string   `json:"slug"`
	ReleaseSnapshot string   `json:"releaseSnapshot,omitempty"`
	HeadSnapshot    string   `json:"headSnapshot,omitempty"`
	Owner           string   `json:"owner,omitempty"`
	Cover           string   `json:"cover,omitempty"`
	Publish         bool     `json:"publish"`
	Pinned          bool     `json:"pinned"`
	AllowComment    bool     `json:"allowComment"`
	Visible         string   `json:"visible"`
	Excerpt         string   `json:"excerpt,omitempty"`
	Categories      []string `json:"categories,omitempty"`
	Tags            []string `json:"tags,omitempty"`
	CreatedAt       string   `json:"createdAt"`
}

type PageBackup struct {
	Name            string `json:"name"`
	Title           string `json:"title"`
	Slug            string `json:"slug"`
	ReleaseSnapshot string `json:"releaseSnapshot,omitempty"`
	HeadSnapshot    string `json:"headSnapshot,omitempty"`
	Owner           string `json:"owner,omitempty"`
	Cover           string `json:"cover,omitempty"`
	Publish         bool   `json:"publish"`
	Pinned          bool   `json:"pinned"`
	AllowComment    bool   `json:"allowComment"`
	Visible         string `json:"visible"`
	Excerpt         string `json:"excerpt,omitempty"`
	CreatedAt       string `json:"createdAt"`
}

type CategoryBackup struct {
	Name        string   `json:"name"`
	DisplayName string   `json:"displayName"`
	Slug        string   `json:"slug"`
	Description string   `json:"description,omitempty"`
	Cover       string   `json:"cover,omitempty"`
	Priority    int      `json:"priority"`
	ParentName  string   `json:"parentName,omitempty"`
	Children    []string `json:"children,omitempty"`
	CreatedAt   string   `json:"createdAt"`
}

type TagBackup struct {
	Name        string `json:"name"`
	DisplayName string `json:"displayName"`
	Slug        string `json:"slug"`
	Color       string `json:"color,omitempty"`
	Cover       string `json:"cover,omitempty"`
	CreatedAt   string `json:"createdAt"`
}

type MenuBackup struct {
	Name        string           `json:"name"`
	DisplayName string           `json:"displayName"`
	Items       []MenuItemBackup `json:"items,omitempty"`
	CreatedAt   string           `json:"createdAt"`
}

type MenuItemBackup struct {
	Name        string           `json:"name"`
	DisplayName string           `json:"displayName"`
	Href        string           `json:"href,omitempty"`
	Target      string           `json:"target,omitempty"`
	Priority    int              `json:"priority"`
	Children    []MenuItemBackup `json:"children,omitempty"`
}

type ConfigMapBackup struct {
	Name      string            `json:"name"`
	Data      map[string]string `json:"data,omitempty"`
	CreatedAt string            `json:"createdAt"`
}
