package console

import (
	"fmt"
	"image"
	"mime"
	"net/http"
	"os"
	"path/filepath"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"

	"openolah/internal/extension/core"
	"openolah/internal/extension/resource"
	"openolah/internal/handler/shared"
	"openolah/internal/media"
)

var (
	storage          media.Storage
	thumbnailService *media.ThumbnailService
	uploadDir        = "./data/uploads"
	thumbnailDir     = "./data/uploads/thumbnails"
	baseURL          = "/uploads"
)

func init() {
	if err := os.MkdirAll(uploadDir, 0755); err != nil {
		panic(fmt.Sprintf("Failed to create upload directory: %v", err))
	}
	if err := os.MkdirAll(thumbnailDir, 0755); err != nil {
		panic(fmt.Sprintf("Failed to create thumbnail directory: %v", err))
	}

	var err error
	storage, err = media.NewLocalStorage(uploadDir, baseURL)
	if err != nil {
		panic(fmt.Sprintf("Failed to initialize storage: %v", err))
	}

	thumbnailService = media.NewThumbnailService(storage, thumbnailDir)
}

func ListMediaFiles(c *gin.Context) {
	opts := resource.ListOptions{
		Page:     shared.ParseIntQuery(c, "page", 1),
		PageSize: shared.ParseIntQuery(c, "size", 100),
	}

	files, err := shared.ListMediaFiles(c.Request.Context(), opts)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to fetch media files"})
		return
	}

	items := make([]interface{}, len(files))
	for i, mf := range files {
		if storage != nil {
			url, _ := storage.GetURL(mf.Spec.FilePath)
			mf.Spec.FilePath = url
		}
		items[i] = convertMediaFileToHaloFormat(mf)
	}

	c.JSON(http.StatusOK, gin.H{
		"items": items,
		"total": len(files),
	})
}

func UploadMediaFile(c *gin.Context) {
	file, header, err := c.Request.FormFile("file")
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Failed to get file from request"})
		return
	}
	defer file.Close()

	ext := filepath.Ext(header.Filename)
	contentType := header.Header.Get("Content-Type")
	if contentType == "" {
		contentType = mime.TypeByExtension(ext)
		if contentType == "" {
			contentType = "application/octet-stream"
		}
	}

	uploadFile := &media.UploadFile{
		Name:        header.Filename,
		Size:        header.Size,
		ContentType: contentType,
		Reader:      file,
		Extension:   ext,
	}

	relativePath, err := storage.Save(uploadFile)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to save file: " + err.Error()})
		return
	}

	fullPath := filepath.Join(uploadDir, relativePath)

	if isImage(contentType) {
		if _, err := getImageDimensions(fullPath); err == nil {
		}

		go func() {
			if err := thumbnailService.GenerateThumbnails(c.Request.Context(), fullPath, relativePath); err != nil {
				fmt.Printf("Failed to generate thumbnails: %v\n", err)
			}
		}()
	}

	username, _ := c.Get("username")
	name := uuid.New().String()

	spec := core.MediaFileSpec{
		DisplayName: header.Filename,
		FileName:    header.Filename,
		FilePath:    relativePath,
		FileSize:    header.Size,
		MimeType:    contentType,
		MediaType:   getMediaType(contentType),
		Owner:       fmt.Sprintf("%v", username),
		UploadedAt:  time.Now(),
	}

	mf, err := shared.CreateMediaFile(c.Request.Context(), name, spec)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to save file info"})
		return
	}

	url, _ := storage.GetURL(mf.Spec.FilePath)
	mf.Spec.FilePath = url

	c.JSON(http.StatusCreated, convertMediaFileToHaloFormat(*mf))
}

func GetMediaFile(c *gin.Context) {
	name := c.Param("id")

	mf, err := shared.GetMediaFile(c.Request.Context(), name)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Media file not found"})
		return
	}

	if storage != nil {
		url, _ := storage.GetURL(mf.Spec.FilePath)
		mf.Spec.FilePath = url
	}

	c.JSON(http.StatusOK, convertMediaFileToHaloFormat(*mf))
}

func DeleteMediaFile(c *gin.Context) {
	name := c.Param("id")

	mf, err := shared.GetMediaFile(c.Request.Context(), name)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Media file not found"})
		return
	}

	if err := storage.Delete(mf.Spec.FilePath); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to delete file"})
		return
	}

	if isImage(mf.Spec.MimeType) {
		baseName := mf.Spec.DisplayName
		ext := filepath.Ext(baseName)
		baseName = baseName[:len(baseName)-len(ext)]
		for _, size := range []string{"thumbnail", "medium", "large"} {
			thumbPath := filepath.Join(thumbnailDir, fmt.Sprintf("%s_%s.jpg", baseName, size))
			os.Remove(thumbPath)
		}
	}

	gvk := resource.GroupVersionKind{
		Group:   core.MediaFileGroup,
		Version: core.MediaFileVersion,
		Kind:    core.MediaFileKind,
	}

	if err := shared.DeleteExtension(c.Request.Context(), name, gvk); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to delete file info"})
		return
	}

	c.JSON(http.StatusNoContent, nil)
}

func isImage(contentType string) bool {
	return contentType == "image/jpeg" || contentType == "image/png" ||
		contentType == "image/gif" || contentType == "image/webp" || contentType == "image/bmp"
}

func getImageDimensions(path string) ([]int, error) {
	file, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer file.Close()

	config, _, err := image.DecodeConfig(file)
	if err != nil {
		return nil, err
	}

	return []int{config.Width, config.Height}, nil
}

func getMediaType(contentType string) string {
	if isImage(contentType) {
		return core.MediaTypeImage
	}
	if contentType == "video/mp4" || contentType == "video/webm" || contentType == "video/ogg" {
		return core.MediaTypeVideo
	}
	if contentType == "audio/mpeg" || contentType == "audio/ogg" || contentType == "audio/wav" {
		return core.MediaTypeAudio
	}
	if contentType == "application/pdf" || contentType == "application/msword" ||
		contentType == "application/vnd.openxmlformats-officedocument.wordprocessingml.document" {
		return core.MediaTypeDocument
	}
	if contentType == "application/zip" || contentType == "application/x-rar-compressed" ||
		contentType == "application/x-7z-compressed" {
		return core.MediaTypeArchive
	}
	return core.MediaTypeOther
}

func convertMediaFileToHaloFormat(mf core.MediaFile) map[string]interface{} {
	return map[string]interface{}{
		"apiVersion": core.MediaFileGroup + "/" + core.MediaFileVersion,
		"kind":       core.MediaFileKind,
		"metadata": map[string]interface{}{
			"name":              mf.Metadata.Name,
			"creationTimestamp": mf.Metadata.CreationTimestamp,
			"labels":            mf.Metadata.Labels,
		},
		"spec": map[string]interface{}{
			"displayName": mf.Spec.DisplayName,
			"fileName":    mf.Spec.FileName,
			"filePath":    mf.Spec.FilePath,
			"fileSize":    mf.Spec.FileSize,
			"mimeType":    mf.Spec.MimeType,
			"mediaType":   mf.Spec.MediaType,
			"owner":       mf.Spec.Owner,
			"uploadedAt":  mf.Spec.UploadedAt,
		},
		"status": mf.Status,
	}
}
