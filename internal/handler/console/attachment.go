package console

import (
	"context"
	"fmt"
	"io"
	"mime"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"

	"openolah/internal/extension/core"
	"openolah/internal/extension/resource"
	"openolah/internal/handler/shared"
	"openolah/internal/media"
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

func toAttachment(mf *core.MediaFile) Attachment {
	permalink := mf.Status.Permalink
	if permalink == "" && mf.Spec.FilePath != "" {
		permalink = mf.Spec.FilePath
	}

	thumbnails := buildThumbnailMap(mf)

	return Attachment{
		APIVersion: core.MediaFileGroup + "/" + core.MediaFileVersion,
		Kind:       core.MediaFileKind,
		Metadata: AttachmentMeta{
			Name:              mf.Metadata.Name,
			UID:               mf.Metadata.Name,
			CreationTimestamp: mf.Spec.UploadedAt.Format(time.RFC3339),
		},
		Spec: AttachmentSpec{
			DisplayName: mf.Spec.DisplayName,
			GroupName:   mf.Spec.GroupName,
			MediaType:   mf.Spec.MimeType,
			OwnerName:   mf.Spec.Owner,
			PolicyName:  mf.Spec.PolicyName,
			Size:        mf.Spec.FileSize,
			Tags:        []string{},
		},
		Status: AttachmentStatus{
			Permalink:  permalink,
			Thumbnails: thumbnails,
		},
	}
}

func buildThumbnailMap(mf *core.MediaFile) map[string]string {
	if mf.Spec.FilePath == "" {
		return nil
	}

	ext := filepath.Ext(mf.Spec.FilePath)
	baseName := strings.TrimSuffix(filepath.Base(mf.Spec.FilePath), ext)

	thumbnails := make(map[string]string)
	sizes := map[string]string{
		"S":  "thumbnail",
		"M":  "medium",
		"L":  "large",
		"XL": "large",
	}
	for key, size := range sizes {
		thumbPath := fmt.Sprintf("/uploads/thumbnails/%s_%s.jpg", baseName, size)
		thumbnails[key] = thumbPath
	}
	return thumbnails
}

func ListAttachments(c *gin.Context) {
	ctx := c.Request.Context()

	opts := resource.ListOptions{
		Page:     shared.ParseIntQuery(c, "page", 1),
		PageSize: shared.ParseIntQuery(c, "size", 10),
	}

	mediaFiles, err := shared.ListMediaFiles(ctx, opts)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to fetch media files"})
		return
	}

	items := make([]Attachment, len(mediaFiles))
	for i, mf := range mediaFiles {
		if storage != nil && mf.Spec.FilePath != "" {
			urlStr, _ := storage.GetURL(mf.Spec.FilePath)
			mf.Status.Permalink = urlStr
		}
		items[i] = toAttachment(&mf)
	}

	c.JSON(http.StatusOK, gin.H{
		"apiVersion":  core.MediaFileGroup + "/" + core.MediaFileVersion,
		"kind":        "AttachmentList",
		"items":       items,
		"first":       opts.Page == 1,
		"last":        len(items) < opts.PageSize,
		"hasNext":     len(items) >= opts.PageSize,
		"hasPrevious": opts.Page > 1,
		"total":       len(items),
		"totalPages":  1,
		"page":        opts.Page,
		"size":        opts.PageSize,
	})
}

func GetAttachment(c *gin.Context) {
	name := c.Param("name")
	ctx := c.Request.Context()

	mediaFile, err := shared.GetMediaFile(ctx, name)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Attachment not found"})
		return
	}

	if storage != nil && mediaFile.Spec.FilePath != "" {
		urlStr, _ := storage.GetURL(mediaFile.Spec.FilePath)
		mediaFile.Status.Permalink = urlStr
	}

	c.JSON(http.StatusOK, toAttachment(mediaFile))
}

func UpdateAttachment(c *gin.Context) {
	name := c.Param("name")
	ctx := c.Request.Context()

	mediaFile, err := shared.GetMediaFile(ctx, name)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Attachment not found"})
		return
	}

	var req Attachment
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	mediaFile.Spec.DisplayName = req.Spec.DisplayName
	if err := shared.UpdateExtension(ctx, mediaFile); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to update attachment"})
		return
	}

	if storage != nil && mediaFile.Spec.FilePath != "" {
		urlStr, _ := storage.GetURL(mediaFile.Spec.FilePath)
		mediaFile.Status.Permalink = urlStr
	}

	c.JSON(http.StatusOK, toAttachment(mediaFile))
}

func DeleteAttachment(c *gin.Context) {
	name := c.Param("name")
	ctx := c.Request.Context()

	mediaFile, err := shared.GetMediaFile(ctx, name)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Attachment not found"})
		return
	}

	if mediaFile.Spec.FilePath != "" {
		if err := storage.Delete(mediaFile.Spec.FilePath); err != nil {
		}
	}

	if isImage(mediaFile.Spec.MimeType) {
		baseName := mediaFile.Spec.DisplayName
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
	if err := shared.DeleteExtension(ctx, name, gvk); err != nil {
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
			if err := thumbnailService.GenerateThumbnails(context.Background(), fullPath, relativePath); err != nil {
				fmt.Printf("Failed to generate thumbnails: %v\n", err)
			}
		}()
	}

	username, _ := c.Get("username")
	name := strconv.FormatInt(time.Now().UnixNano(), 10)

	mediaType := getMediaType(contentType)

	spec := core.MediaFileSpec{
		DisplayName: header.Filename,
		FileName:    header.Filename,
		FilePath:    relativePath,
		FileSize:    header.Size,
		MimeType:    contentType,
		MediaType:   mediaType,
		Owner:       username.(string),
		PolicyName:  "default",
		UploadedAt:  time.Now(),
	}

	mediaFile, err := shared.CreateMediaFile(c.Request.Context(), name, spec)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to save file info"})
		return
	}

	_ = width
	_ = height

	if storage != nil {
		urlStr, _ := storage.GetURL(mediaFile.Spec.FilePath)
		mediaFile.Status.Permalink = urlStr
	}

	c.JSON(http.StatusOK, toAttachment(mediaFile))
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
			if err := thumbnailService.GenerateThumbnails(context.Background(), fullPath, relativePath); err != nil {
				fmt.Printf("Failed to generate thumbnails: %v\n", err)
			}
		}()
	}

	username, _ := c.Get("username")
	name := strconv.FormatInt(time.Now().UnixNano(), 10)

	mediaType := getMediaType(contentType)

	spec := core.MediaFileSpec{
		DisplayName: filename,
		GroupName:   req.GroupName,
		FileName:    filename,
		FilePath:    relativePath,
		FileSize:    size,
		MimeType:    contentType,
		MediaType:   mediaType,
		Owner:       username.(string),
		PolicyName:  req.PolicyName,
		UploadedAt:  time.Now(),
	}

	mediaFile, err := shared.CreateMediaFile(c.Request.Context(), name, spec)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to save file info"})
		return
	}

	_ = width
	_ = height

	if storage != nil {
		urlStr, _ := storage.GetURL(mediaFile.Spec.FilePath)
		mediaFile.Status.Permalink = urlStr
	}

	c.JSON(http.StatusOK, toAttachment(mediaFile))
}

// GetThumbnailViaURI handles thumbnail generation for external image URLs
// This endpoint is used by the theme to display resized external images
func GetThumbnailViaURI(c *gin.Context) {
	uri := c.Query("uri")
	if uri == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "uri parameter is required"})
		return
	}

	// Parse the external URL
	parsedURL, err := url.Parse(uri)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid URI"})
		return
	}

	// Get width parameter (optional)
	width := shared.ParseIntQuery(c, "width", 0)

	// Download the image from external URL
	client := &http.Client{
		Timeout: 30 * time.Second,
		CheckRedirect: func(req *http.Request, via []*http.Request) error {
			return nil
		},
	}

	resp, err := client.Get(uri)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to fetch image: " + err.Error()})
		return
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to fetch image: " + resp.Status})
		return
	}

	// Get content type
	contentType := resp.Header.Get("Content-Type")
	if contentType == "" {
		ext := filepath.Ext(parsedURL.Path)
		contentType = mime.TypeByExtension(ext)
		if contentType == "" {
			contentType = "image/jpeg"
		}
	}

	// If no resize needed, proxy the original image
	if width <= 0 {
		c.DataFromReader(http.StatusOK, resp.ContentLength, contentType, resp.Body, nil)
		return
	}

	// For now, just proxy the image (resizing can be added later)
	// Read the image data
	imageData, err := io.ReadAll(resp.Body)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to read image data"})
		return
	}

	c.Data(http.StatusOK, contentType, imageData)
}
