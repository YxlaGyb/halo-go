package media

import (
	"context"
	"fmt"
	"image"
	"image/jpeg"
	"image/png"
	"os"
	"path/filepath"
	"strings"
	"sync"

	"github.com/disintegration/imaging"
	"github.com/google/uuid"

	"openolah/internal/queue"
)

var (
	thumbnailQueue     queue.Queue
	thumbnailQueueOnce sync.Once
)

const (
	ThumbnailTaskType = "thumbnail_generation"
)

type ThumbnailService struct {
	storage        Storage
	thumbnailDir   string
	defaultSizes   map[string]ThumbnailSize
	thumbnailQueue queue.Queue
}

func NewThumbnailService(storage Storage, thumbnailDir string) *ThumbnailService {
	return &ThumbnailService{
		storage:      storage,
		thumbnailDir: thumbnailDir,
		defaultSizes: DefaultThumbnailSizes,
	}
}

func (s *ThumbnailService) SetQueue(q queue.Queue) {
	s.thumbnailQueue = q
}

func (s *ThumbnailService) GenerateThumbnails(ctx context.Context, sourcePath, relativePath string) error {
	if s.thumbnailQueue != nil {
		return s.enqueueThumbnailTask(ctx, sourcePath, relativePath)
	}
	return s.generateThumbnailsSync(sourcePath, relativePath)
}

func (s *ThumbnailService) enqueueThumbnailTask(ctx context.Context, sourcePath, relativePath string) error {
	payload := map[string]interface{}{
		"source_path":   sourcePath,
		"relative_path": relativePath,
	}
	task := queue.NewTask(uuid.New().String(), ThumbnailTaskType, payload, 3)
	return s.thumbnailQueue.Enqueue(ctx, task)
}

func (s *ThumbnailService) generateThumbnailsSync(sourcePath, relativePath string) error {
	srcFile, err := os.Open(sourcePath)
	if err != nil {
		return fmt.Errorf("failed to open source file: %w", err)
	}
	defer srcFile.Close()

	srcImage, format, err := image.Decode(srcFile)
	if err != nil {
		return fmt.Errorf("failed to decode image: %w", err)
	}

	if err := os.MkdirAll(s.thumbnailDir, 0755); err != nil {
		return fmt.Errorf("failed to create thumbnail directory: %w", err)
	}

	baseName := strings.TrimSuffix(filepath.Base(relativePath), filepath.Ext(relativePath))
	// Remove any remaining leading dot from double-dot filenames
	baseName = strings.TrimRight(baseName, ".")

	for sizeName, size := range s.defaultSizes {
		thumb := imaging.Thumbnail(srcImage, size.Width, size.Height, imaging.Lanczos)

		thumbPath := filepath.Join(s.thumbnailDir, fmt.Sprintf("%s_%s.jpg", baseName, sizeName))
		if err := s.saveImage(thumb, thumbPath, format); err != nil {
			return fmt.Errorf("failed to save thumbnail %s: %w", sizeName, err)
		}
	}

	return nil
}

func (s *ThumbnailService) saveImage(img image.Image, path, format string) error {
	outFile, err := os.Create(path)
	if err != nil {
		return err
	}
	defer outFile.Close()

	opts := &jpeg.Options{Quality: 85}
	if format == "png" {
		return png.Encode(outFile, img)
	}
	return jpeg.Encode(outFile, img, opts)
}

func (s *ThumbnailService) ProcessThumbnailTask(ctx context.Context, task *queue.Task) error {
	sourcePath, ok := task.Payload["source_path"].(string)
	if !ok {
		return fmt.Errorf("invalid source path in task payload")
	}

	relativePath, ok := task.Payload["relative_path"].(string)
	if !ok {
		return fmt.Errorf("invalid relative path in task payload")
	}

	return s.generateThumbnailsSync(sourcePath, relativePath)
}

func (s *ThumbnailService) GetThumbnailURL(relativePath, size string) string {
	baseName := strings.TrimSuffix(filepath.Base(relativePath), filepath.Ext(relativePath))
	thumbFilename := fmt.Sprintf("%s_%s.jpg", baseName, size)
	return filepath.Join(s.thumbnailDir, thumbFilename)
}

type ThumbnailProcessor struct {
	services map[string]*ThumbnailService
	mu       sync.RWMutex
}

func NewThumbnailProcessor() *ThumbnailProcessor {
	return &ThumbnailProcessor{
		services: make(map[string]*ThumbnailService),
	}
}

func (p *ThumbnailProcessor) RegisterStorage(name string, service *ThumbnailService) {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.services[name] = service
}

func (p *ThumbnailProcessor) GetService(name string) *ThumbnailService {
	p.mu.RLock()
	defer p.mu.RUnlock()
	return p.services[name]
}

func (p *ThumbnailProcessor) ProcessTask(ctx context.Context, task *queue.Task) error {
	storageType := "local"
	service := p.GetService(storageType)
	if service == nil {
		return fmt.Errorf("no thumbnail service registered for %s", storageType)
	}
	return service.ProcessThumbnailTask(ctx, task)
}
