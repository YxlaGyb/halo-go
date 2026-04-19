package backup

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"time"

	"gorm.io/gorm"

	"openolah/internal/models"
)

type BackupData struct {
	Version     string    `json:"version"`
	Timestamp   time.Time `json:"timestamp"`
	Users       []UserBackup      `json:"users"`
	Posts       []PostBackup      `json:"posts"`
	Pages       []PageBackup      `json:"pages"`
	Categories  []CategoryBackup  `json:"categories"`
	Tags        []TagBackup       `json:"tags"`
	Menus       []MenuBackup      `json:"menus"`
	Settings    []SettingBackup   `json:"settings"`
}

type UserBackup struct {
	ID          uint   `json:"id"`
	Username    string `json:"username"`
	Email       string `json:"email"`
	Nickname    string `json:"nickname"`
	Role        string `json:"role"`
	Avatar      string `json:"avatar"`
	Description string `json:"description"`
	CreatedAt   string `json:"created_at"`
	UpdatedAt   string `json:"updated_at"`
}

type PostBackup struct {
	ID              uint     `json:"id"`
	Title           string   `json:"title"`
	Slug            string   `json:"slug"`
	Content         string   `json:"content"`
	Status          string   `json:"status"`
	WordCount       int      `json:"word_count"`
	IsTop           bool     `json:"is_top"`
	UserID          uint     `json:"user_id"`
	Thumbnail       string   `json:"thumbnail"`
	Summary         string   `json:"summary"`
	Visits          int64    `json:"visits"`
	CategoryIDs     []uint   `json:"category_ids"`
	TagIDs          []uint   `json:"tag_ids"`
	CreatedAt       string   `json:"created_at"`
	UpdatedAt       string   `json:"updated_at"`
}

type PageBackup struct {
	ID        uint   `json:"id"`
	Title     string `json:"title"`
	Slug      string `json:"slug"`
	Content   string `json:"content"`
	Status    string `json:"status"`
	UserID    uint   `json:"user_id"`
	Thumbnail string `json:"thumbnail"`
	CreatedAt string `json:"created_at"`
	UpdatedAt string `json:"updated_at"`
}

type CategoryBackup struct {
	ID          uint   `json:"id"`
	Name        string `json:"name"`
	Slug        string `json:"slug"`
	Description string `json:"description"`
	ParentID    *uint  `json:"parent_id"`
	Thumbnail   string `json:"thumbnail"`
	Priority    int    `json:"priority"`
	CreatedAt   string `json:"created_at"`
	UpdatedAt   string `json:"updated_at"`
}

type TagBackup struct {
	ID        uint   `json:"id"`
	Name      string `json:"name"`
	Slug      string `json:"slug"`
	Color     string `json:"color"`
	Thumbnail string `json:"thumbnail"`
	CreatedAt string `json:"created_at"`
	UpdatedAt string `json:"updated_at"`
}

type MenuBackup struct {
	ID        uint            `json:"id"`
	Name      string          `json:"name"`
	Slug      string          `json:"slug"`
	Items     []MenuItemBackup `json:"items"`
	CreatedAt string          `json:"created_at"`
	UpdatedAt string          `json:"updated_at"`
}

type MenuItemBackup struct {
	ID         uint            `json:"id"`
	Name       string          `json:"name"`
	URL        string          `json:"url"`
	Priority   int             `json:"priority"`
	ParentID   *uint           `json:"parent_id"`
	TargetRef  *TargetRefBackup `json:"target_ref,omitempty"`
	CreatedAt  string         `json:"created_at"`
	UpdatedAt  string         `json:"updated_at"`
}

type TargetRefBackup struct {
	Kind string `json:"kind"`
	Name string `json:"name"`
}

type SettingBackup struct {
	Key       string `json:"key"`
	Value     string `json:"value"`
	CreatedAt string `json:"created_at"`
	UpdatedAt string `json:"updated_at"`
}

type BackupService struct {
	db *gorm.DB
}

func NewBackupService(db *gorm.DB) *BackupService {
	return &BackupService{db: db}
}

func (s *BackupService) CreateBackup() (string, error) {
	backupDir := "./backups"
	if err := os.MkdirAll(backupDir, 0755); err != nil {
		return "", fmt.Errorf("failed to create backup directory: %w", err)
	}

	data, err := s.exportAllData()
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

func (s *BackupService) exportAllData() (*BackupData, error) {
	data := &BackupData{
		Version:   "1.0",
		Timestamp: time.Now(),
	}

	var err error

	if data.Users, err = s.exportUsers(); err != nil {
		return nil, fmt.Errorf("failed to export users: %w", err)
	}

	if data.Posts, err = s.exportPosts(); err != nil {
		return nil, fmt.Errorf("failed to export posts: %w", err)
	}

	if data.Pages, err = s.exportPages(); err != nil {
		return nil, fmt.Errorf("failed to export pages: %w", err)
	}

	if data.Categories, err = s.exportCategories(); err != nil {
		return nil, fmt.Errorf("failed to export categories: %w", err)
	}

	if data.Tags, err = s.exportTags(); err != nil {
		return nil, fmt.Errorf("failed to export tags: %w", err)
	}

	if data.Menus, err = s.exportMenus(); err != nil {
		return nil, fmt.Errorf("failed to export menus: %w", err)
	}

	if data.Settings, err = s.exportSettings(); err != nil {
		return nil, fmt.Errorf("failed to export settings: %w", err)
	}

	return data, nil
}

func (s *BackupService) exportUsers() ([]UserBackup, error) {
	var users []models.User
	if err := s.db.Find(&users).Error; err != nil {
		return nil, err
	}

	backups := make([]UserBackup, len(users))
	for i, user := range users {
		backups[i] = UserBackup{
			ID:          user.ID,
			Username:    user.Username,
			Email:       user.Email,
			Nickname:    user.Nickname,
			Role:        user.Role,
			Avatar:      user.Avatar,
			Description: user.Description,
			CreatedAt:   user.CreatedAt.Format(time.RFC3339),
			UpdatedAt:   user.UpdatedAt.Format(time.RFC3339),
		}
	}

	return backups, nil
}

func (s *BackupService) exportPosts() ([]PostBackup, error) {
	var posts []models.Post
	if err := s.db.Preload("Categories").Preload("Tags").Find(&posts).Error; err != nil {
		return nil, err
	}

	backups := make([]PostBackup, len(posts))
	for i, post := range posts {
		categoryIDs := make([]uint, len(post.Categories))
		for j, cat := range post.Categories {
			categoryIDs[j] = cat.ID
		}

		tagIDs := make([]uint, len(post.Tags))
		for j, tag := range post.Tags {
			tagIDs[j] = tag.ID
		}

		backups[i] = PostBackup{
			ID:              post.ID,
			Title:           post.Title,
			Slug:            post.Slug,
			Content:         post.Content,
			Status:          post.Status,
			WordCount:       post.WordCount,
			IsTop:           post.IsTop,
			UserID:          post.UserID,
			Thumbnail:       post.Thumbnail,
			Summary:         post.Summary,
			Visits:          post.Visits,
			CategoryIDs:     categoryIDs,
			TagIDs:          tagIDs,
			CreatedAt:       post.CreatedAt.Format(time.RFC3339),
			UpdatedAt:       post.UpdatedAt.Format(time.RFC3339),
		}
	}

	return backups, nil
}

func (s *BackupService) exportPages() ([]PageBackup, error) {
	var pages []models.Page
	if err := s.db.Find(&pages).Error; err != nil {
		return nil, err
	}

	backups := make([]PageBackup, len(pages))
	for i, page := range pages {
		backups[i] = PageBackup{
			ID:        page.ID,
			Title:     page.Title,
			Slug:      page.Slug,
			Content:   page.Content,
			Status:    page.Status,
			UserID:    page.UserID,
			Thumbnail: page.Thumbnail,
			CreatedAt: page.CreatedAt.Format(time.RFC3339),
			UpdatedAt: page.UpdatedAt.Format(time.RFC3339),
		}
	}

	return backups, nil
}

func (s *BackupService) exportCategories() ([]CategoryBackup, error) {
	var categories []models.Category
	if err := s.db.Find(&categories).Error; err != nil {
		return nil, err
	}

	backups := make([]CategoryBackup, len(categories))
	for i, cat := range categories {
		backups[i] = CategoryBackup{
			ID:          cat.ID,
			Name:        cat.Name,
			Slug:        cat.Slug,
			Description: cat.Description,
			ParentID:    cat.ParentID,
			Thumbnail:   cat.Thumbnail,
			Priority:    cat.Priority,
			CreatedAt:   cat.CreatedAt.Format(time.RFC3339),
			UpdatedAt:   cat.UpdatedAt.Format(time.RFC3339),
		}
	}

	return backups, nil
}

func (s *BackupService) exportTags() ([]TagBackup, error) {
	var tags []models.Tag
	if err := s.db.Find(&tags).Error; err != nil {
		return nil, err
	}

	backups := make([]TagBackup, len(tags))
	for i, tag := range tags {
		backups[i] = TagBackup{
			ID:        tag.ID,
			Name:      tag.Name,
			Slug:      tag.Slug,
			Color:     tag.Color,
			Thumbnail: tag.Thumbnail,
			CreatedAt: tag.CreatedAt.Format(time.RFC3339),
			UpdatedAt: tag.UpdatedAt.Format(time.RFC3339),
		}
	}

	return backups, nil
}

func (s *BackupService) exportMenus() ([]MenuBackup, error) {
	var menus []models.Menu
	if err := s.db.Preload("Items").Find(&menus).Error; err != nil {
		return nil, err
	}

	backups := make([]MenuBackup, len(menus))
	for i, menu := range menus {
		items := make([]MenuItemBackup, len(menu.Items))
		for j, item := range menu.Items {
			items[j] = MenuItemBackup{
				ID:        item.ID,
				Name:      item.Name,
				URL:       item.URL,
				Priority:  item.Priority,
				ParentID:  item.ParentID,
				CreatedAt: item.CreatedAt.Format(time.RFC3339),
				UpdatedAt: item.UpdatedAt.Format(time.RFC3339),
			}
			if item.TargetRef != nil {
				items[j].TargetRef = &TargetRefBackup{
					Kind: string(item.TargetRef.Kind),
					Name: item.TargetRef.Name,
				}
			}
		}

		backups[i] = MenuBackup{
			ID:        menu.ID,
			Name:      menu.Name,
			Slug:      menu.Slug,
			Items:     items,
			CreatedAt: menu.CreatedAt.Format(time.RFC3339),
			UpdatedAt: menu.UpdatedAt.Format(time.RFC3339),
		}
	}

	return backups, nil
}

func (s *BackupService) exportSettings() ([]SettingBackup, error) {
	var settings []models.Setting
	if err := s.db.Find(&settings).Error; err != nil {
		return nil, err
	}

	backups := make([]SettingBackup, len(settings))
	for i, setting := range settings {
		backups[i] = SettingBackup{
			Key:       setting.Key,
			Value:     setting.Value,
			CreatedAt: setting.CreatedAt.Format(time.RFC3339),
			UpdatedAt: setting.UpdatedAt.Format(time.RFC3339),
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
