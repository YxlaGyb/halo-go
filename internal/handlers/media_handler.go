package handlers

import (
	"fmt"
	"image"
	"mime"
	"net/http"
	"os"
	"path/filepath"
	"strconv"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"

	"openolah/internal/media"
	"openolah/internal/models"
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
	var mediaFiles []models.MediaFile

	query := db.Model(&models.MediaFile{})

	if err := query.Find(&mediaFiles).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to fetch media files"})
		return
	}

	for i := range mediaFiles {
		if storage != nil {
			url, _ := storage.GetURL(mediaFiles[i].Path)
			mediaFiles[i].Path = url
		}
	}

	c.JSON(http.StatusOK, gin.H{
		"items": mediaFiles,
		"total": len(mediaFiles),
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

	var width, height int
	if isImage(contentType) {
		if dims, err := getImageDimensions(fullPath); err == nil {
			width = dims[0]
			height = dims[1]
		}

		go func() {
			if err := thumbnailService.GenerateThumbnails(c.Request.Context(), fullPath, relativePath); err != nil {
				fmt.Printf("Failed to generate thumbnails: %v\n", err)
			}
		}()
	}

	userID, _ := c.Get("user_id")
	mediaFile := models.MediaFile{
		Name:        header.Filename,
		Path:        relativePath,
		FileType:    contentType,
		Size:        header.Size,
		Width:       width,
		Height:      height,
		StorageType: "local",
		UserID:      userID.(uint),
	}

	if err := db.Create(&mediaFile).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to save file info"})
		return
	}

	url, _ := storage.GetURL(mediaFile.Path)
	mediaFile.Path = url

	c.JSON(http.StatusCreated, mediaFile)
}

func GetMediaFile(c *gin.Context) {
	idStr := c.Param("id")
	id, err := strconv.ParseUint(idStr, 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid media file ID"})
		return
	}

	var mediaFile models.MediaFile
	if err := db.First(&mediaFile, uint(id)).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			c.JSON(http.StatusNotFound, gin.H{"error": "Media file not found"})
		} else {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to fetch media file"})
		}
		return
	}

	if storage != nil {
		url, _ := storage.GetURL(mediaFile.Path)
		mediaFile.Path = url
	}

	c.JSON(http.StatusOK, mediaFile)
}

func DeleteMediaFile(c *gin.Context) {
	idStr := c.Param("id")
	id, err := strconv.ParseUint(idStr, 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid media file ID"})
		return
	}

	var mediaFile models.MediaFile
	if err := db.First(&mediaFile, uint(id)).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			c.JSON(http.StatusNotFound, gin.H{"error": "Media file not found"})
		} else {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to fetch media file"})
		}
		return
	}

	if err := storage.Delete(mediaFile.Path); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to delete file"})
		return
	}

	if isImage(mediaFile.FileType) {
		baseName := mediaFile.Name
		ext := filepath.Ext(baseName)
		baseName = baseName[:len(baseName)-len(ext)]
		for _, size := range []string{"thumbnail", "medium", "large"} {
			thumbPath := filepath.Join(thumbnailDir, fmt.Sprintf("%s_%s.jpg", baseName, size))
			os.Remove(thumbPath)
		}
	}

	if err := db.Delete(&mediaFile).Error; err != nil {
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
