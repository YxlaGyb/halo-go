package backup

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"sync"
	"time"

	"gorm.io/gorm"
	"openolah/internal/extension/migration"
	"openolah/internal/extension/resource"
)

type BackupService struct {
	client      resource.ExtensionClient
	storeBackup *ExtensionStoreBackup
	workDir     string
	backupsDir  string
	mu          sync.Mutex
}

func NewBackupService(db *gorm.DB, client resource.ExtensionClient, workDir string, backupsDir string) *BackupService {
	return &BackupService{
		client:      client,
		storeBackup: NewExtensionStoreBackup(db),
		workDir:     workDir,
		backupsDir:  backupsDir,
	}
}

func (s *BackupService) CreateBackup(ctx context.Context, backup *migration.Backup) error {
	if err := s.client.Create(ctx, backup); err != nil {
		return fmt.Errorf("failed to create backup record: %w", err)
	}

	go s.executeBackup(backup)

	return nil
}

func (s *BackupService) executeBackup(backup *migration.Backup) {
	ctx := context.Background()

	s.updateBackupStatus(ctx, backup, func(status *migration.BackupStatus) {
		now := time.Now()
		status.Phase = migration.BackupPhaseRunning
		status.StartTimestamp = &now
	})

	tempDir, err := os.MkdirTemp("", "halo-full-backup-*")
	if err != nil {
		s.markBackupFailed(ctx, backup, "failed to create temp directory", err.Error())
		return
	}
	defer os.RemoveAll(tempDir)

	extensionsFile := filepath.Join(tempDir, ExtensionsFilename)
	total, excluded, err := s.storeBackup.ExportToFile(ctx, extensionsFile)
	if err != nil {
		s.markBackupFailed(ctx, backup, "failed to export extension stores", err.Error())
		return
	}
	fmt.Printf("Exported %d extension stores, excluded %d\n", total, excluded)

	workdirZip := filepath.Join(tempDir, WorkdirFilename)
	if err := BackupWorkDir(s.workDir, workdirZip); err != nil {
		s.markBackupFailed(ctx, backup, "failed to backup workdir", err.Error())
		return
	}

	if err := os.MkdirAll(s.backupsDir, 0755); err != nil {
		s.markBackupFailed(ctx, backup, "failed to create backups directory", err.Error())
		return
	}

	manifest := NewManifest()
	var timePart string
	if backup.Status.StartTimestamp != nil {
		timePart = backup.Status.StartTimestamp.Format("20060102150405")
	} else {
		timePart = time.Now().Format("20060102150405")
	}
	filename := fmt.Sprintf("%s-%s.zip", timePart, backup.Metadata.Name)
	outputPath := filepath.Join(s.backupsDir, filename)

	if err := CreateBackupPackage(tempDir, outputPath, manifest); err != nil {
		s.markBackupFailed(ctx, backup, "failed to create backup package", err.Error())
		return
	}

	fileInfo, err := os.Stat(outputPath)
	if err != nil {
		s.markBackupFailed(ctx, backup, "failed to get backup file info", err.Error())
		return
	}

	s.updateBackupStatus(ctx, backup, func(status *migration.BackupStatus) {
		now := time.Now()
		status.Phase = migration.BackupPhaseSucceeded
		status.CompletionTimestamp = &now
		status.Filename = filename
		status.Size = fileInfo.Size()
	})

	fmt.Printf("Backup completed: %s\n", filename)
}

func (s *BackupService) updateBackupStatus(ctx context.Context, backup *migration.Backup, updateFn func(*migration.BackupStatus)) {
	s.mu.Lock()
	defer s.mu.Unlock()

	latestBackup := migration.NewBackup(backup.Metadata.Name)
	if err := s.client.Get(ctx, backup.Metadata.Name, latestBackup); err != nil {
		fmt.Printf("Failed to get backup for status update: %v\n", err)
		return
	}

	updateFn(&latestBackup.Status)

	if err := s.client.Update(ctx, latestBackup); err != nil {
		fmt.Printf("Failed to update backup status: %v\n", err)
	}

	backup.Status = latestBackup.Status
}

func (s *BackupService) markBackupFailed(ctx context.Context, backup *migration.Backup, reason, message string) {
	s.updateBackupStatus(ctx, backup, func(status *migration.BackupStatus) {
		now := time.Now()
		status.Phase = migration.BackupPhaseFailed
		status.CompletionTimestamp = &now
		status.FailureReason = reason
		status.FailureMessage = message
	})
}

func (s *BackupService) ListBackups(ctx context.Context) ([]*migration.Backup, error) {
	gvk := resource.GroupVersionKind{
		Group:   migration.BackupGroup,
		Version: migration.BackupVersion,
		Kind:    migration.BackupKind,
	}

	exts, err := s.client.List(ctx, gvk, resource.ListOptions{})
	if err != nil {
		return nil, fmt.Errorf("failed to list backups: %w", err)
	}

	backups := make([]*migration.Backup, 0, len(exts))
	for _, ext := range exts {
		if b, ok := ext.(*migration.Backup); ok {
			backups = append(backups, b)
		}
	}

	return backups, nil
}

func (s *BackupService) GetBackup(ctx context.Context, name string) (*migration.Backup, error) {
	backup := migration.NewBackup(name)
	if err := s.client.Get(ctx, name, backup); err != nil {
		return nil, fmt.Errorf("failed to get backup: %w", err)
	}
	return backup, nil
}

func (s *BackupService) GetBackupFilePath(backup *migration.Backup) string {
	if backup.Status.Filename == "" {
		return ""
	}
	return filepath.Join(s.backupsDir, backup.Status.Filename)
}

func (s *BackupService) DeleteBackup(ctx context.Context, name string) error {
	backup, err := s.GetBackup(ctx, name)
	if err != nil {
		return err
	}

	if backup.Status.Filename != "" {
		backupPath := s.GetBackupFilePath(backup)
		if _, err := os.Stat(backupPath); err == nil {
			if err := os.Remove(backupPath); err != nil {
				fmt.Printf("Warning: failed to delete backup file: %v\n", err)
			}
		}
	}

	gvk := resource.GroupVersionKind{
		Group:   migration.BackupGroup,
		Version: migration.BackupVersion,
		Kind:    migration.BackupKind,
	}

	return s.client.Delete(ctx, name, gvk)
}

func (s *BackupService) EnsureBackupsDir() error {
	return os.MkdirAll(s.backupsDir, 0755)
}
