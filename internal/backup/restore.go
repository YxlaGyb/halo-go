package backup

import (
	"context"
	"fmt"
	"io"
	"mime/multipart"
	"os"
	"path/filepath"

	"gorm.io/gorm"
)

type RestoreService struct {
	storeBackup *ExtensionStoreBackup
	workDir     string
}

func NewRestoreService(db *gorm.DB, workDir string) *RestoreService {
	return &RestoreService{
		storeBackup: NewExtensionStoreBackup(db),
		workDir:     workDir,
	}
}

func (s *RestoreService) Restore(ctx context.Context, backupFilePath string) error {
	tempDir, err := os.MkdirTemp("", "halo-restore-*")
	if err != nil {
		return fmt.Errorf("failed to create temp directory: %w", err)
	}
	defer os.RemoveAll(tempDir)

	if err := UnpackBackup(backupFilePath, tempDir); err != nil {
		return fmt.Errorf("failed to unpack backup: %w", err)
	}

	extensionsFile := filepath.Join(tempDir, ExtensionsFilename)
	if _, err := os.Stat(extensionsFile); err == nil {
		count, err := s.storeBackup.ImportFromFile(ctx, extensionsFile)
		if err != nil {
			return fmt.Errorf("failed to import extension stores: %w", err)
		}
		fmt.Printf("Restored %d extension stores\n", count)
	}

	workdirZip := filepath.Join(tempDir, WorkdirFilename)
	if _, err := os.Stat(workdirZip); err == nil {
		if err := RestoreWorkDir(workdirZip, s.workDir); err != nil {
			return fmt.Errorf("failed to restore workdir: %w", err)
		}
	}

	return nil
}

func (s *RestoreService) RestoreFromUpload(ctx context.Context, file multipart.File) error {
	tempDir, err := os.MkdirTemp("", "halo-restore-*")
	if err != nil {
		return fmt.Errorf("failed to create temp directory: %w", err)
	}
	defer os.RemoveAll(tempDir)

	backupPath := filepath.Join(tempDir, "backup.zip")
	backupFile, err := os.Create(backupPath)
	if err != nil {
		return fmt.Errorf("failed to create temp backup file: %w", err)
	}

	if _, err := io.Copy(backupFile, file); err != nil {
		backupFile.Close()
		return fmt.Errorf("failed to save uploaded file: %w", err)
	}
	backupFile.Close()

	return s.Restore(ctx, backupPath)
}

func (s *RestoreService) RestoreFromReader(ctx context.Context, reader io.Reader) error {
	tempDir, err := os.MkdirTemp("", "halo-restore-*")
	if err != nil {
		return fmt.Errorf("failed to create temp directory: %w", err)
	}
	defer os.RemoveAll(tempDir)

	backupPath := filepath.Join(tempDir, "backup.zip")
	backupFile, err := os.Create(backupPath)
	if err != nil {
		return fmt.Errorf("failed to create temp backup file: %w", err)
	}

	if _, err := io.Copy(backupFile, reader); err != nil {
		backupFile.Close()
		return fmt.Errorf("failed to save backup file: %w", err)
	}
	backupFile.Close()

	return s.Restore(ctx, backupPath)
}
