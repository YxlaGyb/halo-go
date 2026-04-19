package media

import (
	"io"
	"time"
)

type UploadFile struct {
	Name        string
	Size        int64
	ContentType string
	Reader      io.Reader
	Extension   string
}

type Storage interface {
	Save(file *UploadFile) (string, error)
	Delete(path string) error
	GetURL(path string) (string, error)
}

type StorageConfig struct {
	BasePath       string
	BaseURL        string
	MaxFileSize    int64
	AllowedTypes   []string
	ThumbnailSizes map[string]ThumbnailSize
}

type ThumbnailSize struct {
	Width  int
	Height int
}

type MediaOptions struct {
	GenerateThumbnail bool
	Quality            int
}

var DefaultThumbnailSizes = map[string]ThumbnailSize{
	"thumbnail": {Width: 150, Height: 150},
	"medium":    {Width: 300, Height: 300},
	"large":     {Width: 800, Height: 800},
}

type ThumbnailTask struct {
	SourcePath    string
	TargetDir     string
	Sizes         map[string]ThumbnailSize
	MediaFileID   uint
	CreatedAt     time.Time
}

func NewThumbnailTask(sourcePath string, targetDir string, mediaFileID uint) *ThumbnailTask {
	return &ThumbnailTask{
		SourcePath:  sourcePath,
		TargetDir:   targetDir,
		Sizes:       DefaultThumbnailSizes,
		MediaFileID: mediaFileID,
		CreatedAt:   time.Now(),
	}
}
