package handlers

import (
	"fmt"
	"io"
	"mime"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"

	"openolah/internal/media"
	"openolah/internal/models"
)

type Attachment struct {
	APIVersion string           `json:"apiVersion"`
	Kind       string           `json:"kind"`
	Metadata   AttachmentMeta   `json:"metadata"`
	Spec       AttachmentSpec   `json:"spec"`
	Status     AttachmentStatus `json:"status"`
}

type AttachmentMeta struct {
	Name              string `json:"name"`
	UID               string `json:"uid,omitempty"`
	CreationTimestamp string `json:"creationTimestamp,omitempty"`
}

type AttachmentSpec struct {
	DisplayName string   `json:"displayName"`
	GroupName   string   `json:"groupName"`
	MediaType   string   `json:"mediaType"`
	OwnerName   string   `json:"ownerName"`
	PolicyName  string   `json:"policyName"`
	Size        int64    `json:"size"`
	Tags        []string `json:"tags"`
}

type AttachmentStatus struct {
	Permalink  string            `json:"permalink"`
	Thumbnails map[string]string `json:"thumbnails,omitempty"`
}

func toAttachment(mf models.MediaFile, username string) Attachment {
	return Attachment{
		APIVersion: "storage.halo.run/v1alpha1",
		Kind:       "Attachment",
		Metadata: AttachmentMeta{
			Name:              strconv.FormatUint(uint64(mf.ID), 10),
			UID:               strconv.FormatUint(uint64(mf.ID), 10),
			CreationTimestamp: mf.CreatedAt.Format(time.RFC3339),
		},
		Spec: AttachmentSpec{
			DisplayName: mf.Name,
			GroupName:   "",
			MediaType:   mf.FileType,
			OwnerName:   username,
			PolicyName:  "default",
			Size:        mf.Size,
			Tags:        []string{},
		},
		Status: AttachmentStatus{
			Permalink:  mf.Path,
			Thumbnails: nil,
		},
	}
}

func ListAttachments(c *gin.Context) {
	var mediaFiles []models.MediaFile

	query := db.Model(&models.MediaFile{})

	if err := query.Find(&mediaFiles).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to fetch media files"})
		return
	}

	username, _ := c.Get("username")
	items := make([]Attachment, len(mediaFiles))
	for i, mf := range mediaFiles {
		if storage != nil {
			url, _ := storage.GetURL(mf.Path)
			mf.Path = url
		}
		items[i] = toAttachment(mf, username.(string))
	}

	c.JSON(http.StatusOK, gin.H{
		"apiVersion":  "storage.halo.run/v1alpha1",
		"kind":        "AttachmentList",
		"items":       items,
		"first":       true,
		"last":        true,
		"hasNext":     false,
		"hasPrevious": false,
		"total":       len(items),
		"totalPages":  1,
		"page":        1,
		"size":        len(items),
	})
}

func GetAttachment(c *gin.Context) {
	name := c.Param("name")

	id, err := strconv.ParseUint(name, 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid attachment ID"})
		return
	}

	var mediaFile models.MediaFile
	if err := db.First(&mediaFile, uint(id)).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			c.JSON(http.StatusNotFound, gin.H{"error": "Attachment not found"})
		} else {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to fetch attachment"})
		}
		return
	}

	if storage != nil {
		url, _ := storage.GetURL(mediaFile.Path)
		mediaFile.Path = url
	}

	username, _ := c.Get("username")
	c.JSON(http.StatusOK, toAttachment(mediaFile, username.(string)))
}

func UpdateAttachment(c *gin.Context) {
	name := c.Param("name")

	id, err := strconv.ParseUint(name, 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid attachment ID"})
		return
	}

	var mediaFile models.MediaFile
	if err := db.First(&mediaFile, uint(id)).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			c.JSON(http.StatusNotFound, gin.H{"error": "Attachment not found"})
		} else {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to fetch attachment"})
		}
		return
	}

	var req Attachment
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	mediaFile.Name = req.Spec.DisplayName
	if err := db.Save(&mediaFile).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to update attachment"})
		return
	}

	if storage != nil {
		url, _ := storage.GetURL(mediaFile.Path)
		mediaFile.Path = url
	}

	username, _ := c.Get("username")
	c.JSON(http.StatusOK, toAttachment(mediaFile, username.(string)))
}

func DeleteAttachment(c *gin.Context) {
	name := c.Param("name")

	id, err := strconv.ParseUint(name, 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid attachment ID"})
		return
	}

	var mediaFile models.MediaFile
	if err := db.First(&mediaFile, uint(id)).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			c.JSON(http.StatusNotFound, gin.H{"error": "Attachment not found"})
		} else {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to fetch attachment"})
		}
		return
	}

	if err := storage.Delete(mediaFile.Path); err != nil {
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
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to delete attachment"})
		return
	}

	c.Status(http.StatusNoContent)
}

func UploadAttachment(c *gin.Context) {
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
	username, _ := c.Get("username")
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

	c.JSON(http.StatusOK, toAttachment(mediaFile, username.(string)))
}

func ExternalTransferAttachment(c *gin.Context) {
	var req struct {
		URL        string `json:"url"`
		PolicyName string `json:"policyName"`
		GroupName  string `json:"groupName"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	parsedURL, err := url.Parse(req.URL)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid URL"})
		return
	}

	client := &http.Client{
		Timeout: 30 * time.Second,
		CheckRedirect: func(req *http.Request, via []*http.Request) error {
			return nil
		},
	}

	resp, err := client.Get(req.URL)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to download file: " + err.Error()})
		return
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to download file: " + resp.Status})
		return
	}

	filename := filepath.Base(parsedURL.Path)
	if filename == "" || filename == "." {
		filename = "downloaded_file"
	}

	ext := filepath.Ext(filename)
	contentType := resp.Header.Get("Content-Type")
	if contentType == "" {
		contentType = mime.TypeByExtension(ext)
		if contentType == "" {
			contentType = "application/octet-stream"
		}
	}

	tempFile, err := os.CreateTemp("", "download-*"+ext)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to create temp file"})
		return
	}
	defer os.Remove(tempFile.Name())
	defer tempFile.Close()

	size, err := io.Copy(tempFile, resp.Body)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to save downloaded file"})
		return
	}
	tempFile.Close()

	file, err := os.Open(tempFile.Name())
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to open temp file"})
		return
	}
	defer file.Close()

	uploadFile := &media.UploadFile{
		Name:        filename,
		Size:        size,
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
			if err := thumbnailService.GenerateThumbnails(nil, fullPath, relativePath); err != nil {
				fmt.Printf("Failed to generate thumbnails: %v\n", err)
			}
		}()
	}

	userID, _ := c.Get("user_id")
	username, _ := c.Get("username")
	mediaFile := models.MediaFile{
		Name:        filename,
		Path:        relativePath,
		FileType:    contentType,
		Size:        size,
		Width:       width,
		Height:      height,
		StorageType: "local",
		UserID:      userID.(uint),
	}

	if err := db.Create(&mediaFile).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to save file info"})
		return
	}

	fileURL, _ := storage.GetURL(mediaFile.Path)
	mediaFile.Path = fileURL

	c.JSON(http.StatusOK, toAttachment(mediaFile, username.(string)))
}
