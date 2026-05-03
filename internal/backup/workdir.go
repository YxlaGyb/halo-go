package backup

import (
	"archive/zip"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
)

var defaultExcludes = []string{
	".git",
	"node_modules",
	"db",
	"logs",
	"indices",
	"backups",
	".idea",
	".vscode",
	"docker-compose.yaml",
	"docker-compose.yml",
	"mysql",
	"mysqlBackup",
}

func BackupWorkDir(workDir string, destZip string) error {
	absWorkDir, err := filepath.Abs(workDir)
	if err != nil {
		return fmt.Errorf("failed to get absolute path: %w", err)
	}

	absDestZip, err := filepath.Abs(destZip)
	if err != nil {
		return fmt.Errorf("failed to get absolute path for dest: %w", err)
	}

	zipFile, err := os.Create(absDestZip)
	if err != nil {
		return fmt.Errorf("failed to create zip file: %w", err)
	}
	defer zipFile.Close()

	zipWriter := zip.NewWriter(zipFile)
	defer zipWriter.Close()

	err = filepath.Walk(absWorkDir, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}

		relPath, err := filepath.Rel(absWorkDir, path)
		if err != nil {
			return err
		}

		if relPath == "." {
			return nil
		}

		parts := strings.Split(relPath, string(filepath.Separator))
		for _, part := range parts {
			if shouldExclude(part) {
				if info.IsDir() {
					return filepath.SkipDir
				}
				return nil
			}
		}

		if isExcludedPath(relPath) {
			if info.IsDir() {
				return filepath.SkipDir
			}
			return nil
		}

		if info.IsDir() {
			_, err := zipWriter.Create(relPath + "/")
			return err
		}

		writer, err := zipWriter.Create(relPath)
		if err != nil {
			return err
		}

		file, err := os.Open(path)
		if err != nil {
			return err
		}
		defer file.Close()

		_, err = io.Copy(writer, file)
		return err
	})

	return err
}

func RestoreWorkDir(zipPath string, workDir string) error {
	absZipPath, err := filepath.Abs(zipPath)
	if err != nil {
		return fmt.Errorf("failed to get absolute path: %w", err)
	}

	absWorkDir, err := filepath.Abs(workDir)
	if err != nil {
		return fmt.Errorf("failed to get absolute path for workdir: %w", err)
	}

	reader, err := zip.OpenReader(absZipPath)
	if err != nil {
		return fmt.Errorf("failed to open zip file: %w", err)
	}
	defer reader.Close()

	for _, file := range reader.File {
		destPath := filepath.Join(absWorkDir, file.Name)

		if !strings.HasPrefix(filepath.Clean(destPath), absWorkDir) {
			return fmt.Errorf("invalid file path: %s", file.Name)
		}

		if file.FileInfo().IsDir() {
			if err := os.MkdirAll(destPath, file.Mode()); err != nil {
				return fmt.Errorf("failed to create directory: %w", err)
			}
			continue
		}

		if err := os.MkdirAll(filepath.Dir(destPath), 0755); err != nil {
			return fmt.Errorf("failed to create parent directory: %w", err)
		}

		destFile, err := os.OpenFile(destPath, os.O_WRONLY|os.O_CREATE|os.O_TRUNC, file.Mode())
		if err != nil {
			return fmt.Errorf("failed to create file: %w", err)
		}

		srcFile, err := file.Open()
		if err != nil {
			destFile.Close()
			return fmt.Errorf("failed to open zip entry: %w", err)
		}

		_, err = io.Copy(destFile, srcFile)
		srcFile.Close()
		destFile.Close()

		if err != nil {
			return fmt.Errorf("failed to write file: %w", err)
		}
	}

	return nil
}

func shouldExclude(name string) bool {
	for _, exclude := range defaultExcludes {
		if name == exclude {
			return true
		}
	}
	return false
}

func isExcludedPath(relPath string) bool {
	normalizedPath := filepath.ToSlash(relPath)

	excludedPaths := []string{
		"attachments/thumbnails",
	}

	for _, excluded := range excludedPaths {
		if strings.HasPrefix(normalizedPath, excluded) {
			return true
		}
	}

	return false
}
