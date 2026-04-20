package backup

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"time"

	"openolah/internal/extension/content"
	"openolah/internal/extension/core"
	"openolah/internal/extension/resource"
	"openolah/internal/extension/security"
	"openolah/internal/extension/settings"
)

type BackupData struct {
	Version     string          `json:"version"`
	Timestamp   time.Time       `json:"timestamp"`
	Users       []UserBackup    `json:"users"`
	Posts       []PostBackup    `json:"posts"`
	Pages       []PageBackup    `json:"pages"`
	Categories  []CategoryBackup `json:"categories"`
	Tags        []TagBackup     `json:"tags"`
	Menus       []MenuBackup    `json:"menus"`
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
	Name           string   `json:"name"`
	Title          string   `json:"title"`
	Slug           string   `json:"slug"`
	ReleaseSnapshot string  `json:"releaseSnapshot,omitempty"`
	HeadSnapshot   string   `json:"headSnapshot,omitempty"`
	Owner          string   `json:"owner,omitempty"`
	Cover          string   `json:"cover,omitempty"`
	Publish        bool     `json:"publish"`
	Pinned         bool     `json:"pinned"`
	AllowComment   bool     `json:"allowComment"`
	Visible        string   `json:"visible"`
	Excerpt        string   `json:"excerpt,omitempty"`
	Categories     []string `json:"categories,omitempty"`
	Tags           []string `json:"tags,omitempty"`
	CreatedAt      string   `json:"createdAt"`
}

type PageBackup struct {
	Name           string `json:"name"`
	Title          string `json:"title"`
	Slug           string `json:"slug"`
	ReleaseSnapshot string `json:"releaseSnapshot,omitempty"`
	HeadSnapshot   string `json:"headSnapshot,omitempty"`
	Owner          string `json:"owner,omitempty"`
	Cover          string `json:"cover,omitempty"`
	Publish        bool   `json:"publish"`
	Pinned         bool   `json:"pinned"`
	AllowComment   bool   `json:"allowComment"`
	Visible        string `json:"visible"`
	Excerpt        string `json:"excerpt,omitempty"`
	CreatedAt      string `json:"createdAt"`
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
	Name        string          `json:"name"`
	DisplayName string          `json:"displayName"`
	Items       []MenuItemBackup `json:"items,omitempty"`
	CreatedAt   string          `json:"createdAt"`
}

type MenuItemBackup struct {
	Name        string          `json:"name"`
	DisplayName string          `json:"displayName"`
	Href        string          `json:"href,omitempty"`
	Target      string          `json:"target,omitempty"`
	Priority    int             `json:"priority"`
	Children    []MenuItemBackup `json:"children,omitempty"`
}

type ConfigMapBackup struct {
	Name      string            `json:"name"`
	Data      map[string]string `json:"data,omitempty"`
	CreatedAt string            `json:"createdAt"`
}

type BackupService struct {
	client resource.ExtensionClient
}

func NewBackupService(client resource.ExtensionClient) *BackupService {
	return &BackupService{client: client}
}

func (s *BackupService) CreateBackup() (string, error) {
	backupDir := "./backups"
	if err := os.MkdirAll(backupDir, 0755); err != nil {
		return "", fmt.Errorf("failed to create backup directory: %w", err)
	}

	data, err := s.exportAllData(context.Background())
	if err != nil {
		return "", fmt.Errorf("failed to export data: %w", err)
	}

	filename := fmt.Sprintf("backup_%s.json", time.Now().Format("20060102_150405"))
	filepath := filepath.Join(backupDir, filename)

	jsonData, err := json.MarshalIndent(data, "", "  ")
	if err != nil {
		return "", fmt.Errorf("failed to marshal backup data: %w", err)
	}

	if err := os.WriteFile(filepath, jsonData, 0644); err != nil {
		return "", fmt.Errorf("failed to write backup file: %w", err)
	}

	return filename, nil
}

func (s *BackupService) exportAllData(ctx context.Context) (*BackupData, error) {
	data := &BackupData{
		Version:   "2.0",
		Timestamp: time.Now(),
	}

	var err error

	if data.Users, err = s.exportUsers(ctx); err != nil {
		return nil, fmt.Errorf("failed to export users: %w", err)
	}

	if data.Posts, err = s.exportPosts(ctx); err != nil {
		return nil, fmt.Errorf("failed to export posts: %w", err)
	}

	if data.Pages, err = s.exportPages(ctx); err != nil {
		return nil, fmt.Errorf("failed to export pages: %w", err)
	}

	if data.Categories, err = s.exportCategories(ctx); err != nil {
		return nil, fmt.Errorf("failed to export categories: %w", err)
	}

	if data.Tags, err = s.exportTags(ctx); err != nil {
		return nil, fmt.Errorf("failed to export tags: %w", err)
	}

	if data.Menus, err = s.exportMenus(ctx); err != nil {
		return nil, fmt.Errorf("failed to export menus: %w", err)
	}

	if data.ConfigMaps, err = s.exportConfigMaps(ctx); err != nil {
		return nil, fmt.Errorf("failed to export configMaps: %w", err)
	}

	return data, nil
}

func (s *BackupService) exportUsers(ctx context.Context) ([]UserBackup, error) {
	gvk := resource.GroupVersionKind{
		Group:   security.UserGroup,
		Version: security.UserVersion,
		Kind:    security.UserKind,
	}
	exts, err := s.client.List(ctx, gvk, resource.ListOptions{})
	if err != nil {
		return nil, err
	}

	backups := make([]UserBackup, 0, len(exts))
	for _, ext := range exts {
		if user, ok := ext.(*security.User); ok {
			backups = append(backups, UserBackup{
				Name:        user.Metadata.Name,
				DisplayName: user.Spec.DisplayName,
				Email:       user.Spec.Email,
				Phone:       user.Spec.Phone,
				Avatar:      user.Spec.Avatar,
				Bio:         user.Spec.Bio,
				Disabled:    user.Spec.Disabled,
				CreatedAt:   user.Metadata.CreationTimestamp.Format(time.RFC3339),
			})
		}
	}

	return backups, nil
}

func (s *BackupService) exportPosts(ctx context.Context) ([]PostBackup, error) {
	gvk := resource.GroupVersionKind{
		Group:   content.PostGroup,
		Version: content.PostVersion,
		Kind:    content.PostKind,
	}
	exts, err := s.client.List(ctx, gvk, resource.ListOptions{})
	if err != nil {
		return nil, err
	}

	backups := make([]PostBackup, 0, len(exts))
	for _, ext := range exts {
		if post, ok := ext.(*content.Post); ok {
			var excerpt string
			if !post.Spec.Excerpt.AutoGenerate {
				excerpt = post.Spec.Excerpt.Raw
			}
			backups = append(backups, PostBackup{
				Name:            post.Metadata.Name,
				Title:           post.Spec.Title,
				Slug:            post.Spec.Slug,
				ReleaseSnapshot: post.Spec.ReleaseSnapshot,
				HeadSnapshot:     post.Spec.HeadSnapshot,
				Owner:           post.Spec.Owner,
				Cover:           post.Spec.Cover,
				Publish:         post.Spec.Publish,
				Pinned:          post.Spec.Pinned,
				AllowComment:    post.Spec.AllowComment,
				Visible:         string(post.Spec.Visible),
				Excerpt:         excerpt,
				Categories:      post.Spec.Categories,
				Tags:            post.Spec.Tags,
				CreatedAt:       post.Metadata.CreationTimestamp.Format(time.RFC3339),
			})
		}
	}

	return backups, nil
}

func (s *BackupService) exportPages(ctx context.Context) ([]PageBackup, error) {
	gvk := resource.GroupVersionKind{
		Group:   content.SinglePageGroup,
		Version: content.SinglePageVersion,
		Kind:    content.SinglePageKind,
	}
	exts, err := s.client.List(ctx, gvk, resource.ListOptions{})
	if err != nil {
		return nil, err
	}

	backups := make([]PageBackup, 0, len(exts))
	for _, ext := range exts {
		if page, ok := ext.(*content.SinglePage); ok {
			var excerpt string
			if !page.Spec.Excerpt.AutoGenerate {
				excerpt = page.Spec.Excerpt.Raw
			}
			backups = append(backups, PageBackup{
				Name:            page.Metadata.Name,
				Title:           page.Spec.Title,
				Slug:            page.Spec.Slug,
				ReleaseSnapshot: page.Spec.ReleaseSnapshot,
				HeadSnapshot:     page.Spec.HeadSnapshot,
				Owner:           page.Spec.Owner,
				Cover:           page.Spec.Cover,
				Publish:         page.Spec.Publish,
				Pinned:          page.Spec.Pinned,
				AllowComment:    page.Spec.AllowComment,
				Visible:         string(page.Spec.Visible),
				Excerpt:         excerpt,
				CreatedAt:       page.Metadata.CreationTimestamp.Format(time.RFC3339),
			})
		}
	}

	return backups, nil
}

func (s *BackupService) exportCategories(ctx context.Context) ([]CategoryBackup, error) {
	gvk := resource.GroupVersionKind{
		Group:   content.CategoryGroup,
		Version: content.CategoryVersion,
		Kind:    content.CategoryKind,
	}
	exts, err := s.client.List(ctx, gvk, resource.ListOptions{})
	if err != nil {
		return nil, err
	}

	backups := make([]CategoryBackup, 0, len(exts))
	for _, ext := range exts {
		if cat, ok := ext.(*content.Category); ok {
			backups = append(backups, CategoryBackup{
				Name:        cat.Metadata.Name,
				DisplayName: cat.Spec.DisplayName,
				Slug:        cat.Spec.Slug,
				Description: cat.Spec.Description,
				Cover:       cat.Spec.Cover,
				Priority:    cat.Spec.Priority,
				ParentName:  cat.Spec.ParentName,
				Children:    cat.Spec.Children,
				CreatedAt:   cat.Metadata.CreationTimestamp.Format(time.RFC3339),
			})
		}
	}

	return backups, nil
}

func (s *BackupService) exportTags(ctx context.Context) ([]TagBackup, error) {
	gvk := resource.GroupVersionKind{
		Group:   content.TagGroup,
		Version: content.TagVersion,
		Kind:    content.TagKind,
	}
	exts, err := s.client.List(ctx, gvk, resource.ListOptions{})
	if err != nil {
		return nil, err
	}

	backups := make([]TagBackup, 0, len(exts))
	for _, ext := range exts {
		if tag, ok := ext.(*content.Tag); ok {
			backups = append(backups, TagBackup{
				Name:        tag.Metadata.Name,
				DisplayName: tag.Spec.DisplayName,
				Slug:        tag.Spec.Slug,
				Color:       tag.Spec.Color,
				Cover:       tag.Spec.Cover,
				CreatedAt:   tag.Metadata.CreationTimestamp.Format(time.RFC3339),
			})
		}
	}

	return backups, nil
}

func (s *BackupService) exportMenus(ctx context.Context) ([]MenuBackup, error) {
	gvk := resource.GroupVersionKind{
		Group:   core.MenuGroup,
		Version: core.MenuVersion,
		Kind:    core.MenuKind,
	}
	exts, err := s.client.List(ctx, gvk, resource.ListOptions{})
	if err != nil {
		return nil, err
	}

	backups := make([]MenuBackup, 0, len(exts))
	for _, ext := range exts {
		if menu, ok := ext.(*core.Menu); ok {
			items := s.convertMenuItems(menu.Spec.MenuItems)
			backups = append(backups, MenuBackup{
				Name:        menu.Metadata.Name,
				DisplayName: menu.Spec.DisplayName,
				Items:       items,
				CreatedAt:   menu.Metadata.CreationTimestamp.Format(time.RFC3339),
			})
		}
	}

	return backups, nil
}

func (s *BackupService) convertMenuItems(items []core.MenuItem) []MenuItemBackup {
	if len(items) == 0 {
		return nil
	}
	backups := make([]MenuItemBackup, len(items))
	for i, item := range items {
		backups[i] = MenuItemBackup{
			Name:        item.Name,
			DisplayName: item.DisplayName,
			Href:        item.Href,
			Target:      item.Target,
			Priority:    item.Priority,
			Children:    s.convertMenuItems(item.Children),
		}
	}
	return backups
}

func (s *BackupService) exportConfigMaps(ctx context.Context) ([]ConfigMapBackup, error) {
	gvk := resource.GroupVersionKind{
		Group:   settings.ConfigMapGroup,
		Version: settings.ConfigMapVersion,
		Kind:    settings.ConfigMapKind,
	}
	exts, err := s.client.List(ctx, gvk, resource.ListOptions{})
	if err != nil {
		return nil, err
	}

	backups := make([]ConfigMapBackup, 0, len(exts))
	for _, ext := range exts {
		if cm, ok := ext.(*settings.ConfigMap); ok {
			backups = append(backups, ConfigMapBackup{
				Name:      cm.Metadata.Name,
				Data:      cm.Data,
				CreatedAt: cm.Metadata.CreationTimestamp.Format(time.RFC3339),
			})
		}
	}

	return backups, nil
}

func (s *BackupService) ListBackups() ([]os.FileInfo, error) {
	backupDir := "./backups"
	
	entries, err := os.ReadDir(backupDir)
	if err != nil {
		if os.IsNotExist(err) {
			return []os.FileInfo{}, nil
		}
		return nil, err
	}

	var files []os.FileInfo
	for _, entry := range entries {
		if !entry.IsDir() && filepath.Ext(entry.Name()) == ".json" {
			info, err := entry.Info()
			if err != nil {
				continue
			}
			files = append(files, info)
		}
	}

	return files, nil
}

func (s *BackupService) GetBackupPath(filename string) string {
	return filepath.Join("./backups", filename)
}
