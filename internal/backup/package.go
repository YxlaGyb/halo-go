package backup

import (
	"archive/zip"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"time"
)

const ManifestFilename = "manifest.json"
const ExtensionsFilename = "extensions.data"
const WorkdirFilename = "workdir.zip"

type Manifest struct {
	Version          string    `json:"version"`
	Timestamp        time.Time `json:"timestamp"`
	ExtensionsFormat string    `json:"extensionsFormat"`
	WorkdirFormat    string    `json:"workdirFormat"`
}

func NewManifest() *Manifest {
	return &Manifest{
		Version:          "1.0",
		Timestamp:        time.Now(),
		ExtensionsFormat: "json",
		WorkdirFormat:    "zip",
	}
}

func CreateBackupPackage(tempDir string, outputPath string, manifest *Manifest) error {
	outputFile, err := os.Create(outputPath)
	if err != nil {
		return fmt.Errorf("failed to create backup file: %w", err)
	}
	defer outputFile.Close()

	zipWriter := zip.NewWriter(outputFile)
	defer zipWriter.Close()

	if err := addManifestToZip(zipWriter, manifest); err != nil {
		return fmt.Errorf("failed to add manifest: %w", err)
	}

	if err := addFileToZip(zipWriter, filepath.Join(tempDir, ExtensionsFilename), ExtensionsFilename); err != nil {
		if !os.IsNotExist(err) {
			return fmt.Errorf("failed to add extensions data: %w", err)
		}
	}

	if err := addFileToZip(zipWriter, filepath.Join(tempDir, WorkdirFilename), WorkdirFilename); err != nil {
		if !os.IsNotExist(err) {
			return fmt.Errorf("failed to add workdir: %w", err)
		}
	}

	return nil
}

func addManifestToZip(zipWriter *zip.Writer, manifest *Manifest) error {
	manifestData, err := json.MarshalIndent(manifest, "", "  ")
	if err != nil {
		return fmt.Errorf("failed to marshal manifest: %w", err)
	}

	writer, err := zipWriter.Create(ManifestFilename)
	if err != nil {
		return fmt.Errorf("failed to create manifest entry: %w", err)
	}

	if _, err := writer.Write(manifestData); err != nil {
		return fmt.Errorf("failed to write manifest: %w", err)
	}

	return nil
}

func addFileToZip(zipWriter *zip.Writer, filePath string, zipPath string) error {
	file, err := os.Open(filePath)
	if err != nil {
		return err
	}
	defer file.Close()

	info, err := file.Stat()
	if err != nil {
		return err
	}

	header, err := zip.FileInfoHeader(info)
	if err != nil {
		return err
	}
	header.Name = zipPath
	header.Method = zip.Deflate

	writer, err := zipWriter.CreateHeader(header)
	if err != nil {
		return err
	}

	_, err = io.Copy(writer, file)
	return err
}

func UnpackBackup(zipPath string, targetDir string) error {
	reader, err := zip.OpenReader(zipPath)
	if err != nil {
		return fmt.Errorf("failed to open backup file: %w", err)
	}
	defer reader.Close()

	if err := os.MkdirAll(targetDir, 0755); err != nil {
		return fmt.Errorf("failed to create target directory: %w", err)
	}

	for _, file := range reader.File {
		if err := extractFile(file, targetDir); err != nil {
			return fmt.Errorf("failed to extract %s: %w", file.Name, err)
		}
	}

	return nil
}

func extractFile(file *zip.File, targetDir string) error {
	filePath := filepath.Join(targetDir, file.Name)

	if !isPathSafe(targetDir, filePath) {
		return fmt.Errorf("unsafe file path: %s", file.Name)
	}

	if file.FileInfo().IsDir() {
		return os.MkdirAll(filePath, file.Mode())
	}

	if err := os.MkdirAll(filepath.Dir(filePath), 0755); err != nil {
		return err
	}

	reader, err := file.Open()
	if err != nil {
		return err
	}
	defer reader.Close()

	writer, err := os.OpenFile(filePath, os.O_WRONLY|os.O_CREATE|os.O_TRUNC, file.Mode())
	if err != nil {
		return err
	}
	defer writer.Close()

	_, err = io.Copy(writer, reader)
	return err
}

func isPathSafe(basePath string, targetPath string) bool {
	absBase, err := filepath.Abs(basePath)
	if err != nil {
		return false
	}

	absTarget, err := filepath.Abs(targetPath)
	if err != nil {
		return false
	}

	rel, err := filepath.Rel(absBase, absTarget)
	if err != nil {
		return false
	}

	return rel != ".." && !filepath.IsAbs(rel) && len(rel) >= 2 && rel[:2] != ".."
}

func ReadManifest(zipPath string) (*Manifest, error) {
	reader, err := zip.OpenReader(zipPath)
	if err != nil {
		return nil, fmt.Errorf("failed to open backup file: %w", err)
	}
	defer reader.Close()

	for _, file := range reader.File {
		if file.Name == ManifestFilename {
			reader, err := file.Open()
			if err != nil {
				return nil, err
			}
			defer reader.Close()

			data, err := io.ReadAll(reader)
			if err != nil {
				return nil, err
			}

			var manifest Manifest
			if err := json.Unmarshal(data, &manifest); err != nil {
				return nil, fmt.Errorf("failed to parse manifest: %w", err)
			}

			return &manifest, nil
		}
	}

	return nil, fmt.Errorf("manifest not found in backup")
}
