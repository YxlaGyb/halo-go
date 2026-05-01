package backup

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"time"

	"openolah/internal/extension/resource"
	"openolah/internal/models"
)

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

func (s *BackupService) exportAllData(ctx context.Context) (*models.BackupData, error) {
	data := &models.BackupData{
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
