package handlers

import (
	"fmt"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"

	"openolah/internal/extension/content"
	"openolah/internal/extension/resource"
)

type PageRequest struct {
	Title       string `json:"title"`
	Slug        string `json:"slug"`
	Content     string `json:"content"`
	Status      string `json:"status"`
	Thumbnail   string `json:"thumbnail"`
	Excerpt     string `json:"excerpt"`
	AllowComment bool   `json:"allowComment"`
}

func ListPages(c *gin.Context) {
	opts := resource.ListOptions{
		Page:     parseIntQuery(c, "page", 1),
		PageSize: parseIntQuery(c, "size", 20),
	}

	pages, err := listSinglePages(c.Request.Context(), opts)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	items := make([]interface{}, len(pages))
	for i, page := range pages {
		items[i] = convertPageToHaloFormat(page)
	}

	c.JSON(http.StatusOK, gin.H{
		"items": items,
		"total": len(pages),
		"page":  opts.Page,
		"size":  opts.PageSize,
	})
}

func GetPage(c *gin.Context) {
	name := c.Param("id")

	page, err := getSinglePage(c.Request.Context(), name)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "page not found"})
		return
	}

	c.JSON(http.StatusOK, convertPageToHaloFormat(*page))
}

func CreatePage(c *gin.Context) {
	var req PageRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	username, _ := c.Get("username")
	name := uuid.New().String()

	if req.Status == "" {
		req.Status = "DRAFT"
	}

	publish := req.Status == "PUBLISHED"
	var publishTime *time.Time
	if publish {
		now := time.Now()
		publishTime = &now
	}

	spec := content.SinglePageSpec{
		Title:        req.Title,
		Slug:         req.Slug,
		Owner:        fmt.Sprintf("%v", username),
		Deleted:      false,
		Publish:      publish,
		PublishTime:  publishTime,
		AllowComment: req.AllowComment,
		Visible:      content.VisiblePublic,
		Excerpt: content.PostExcerpt{
			AutoGenerate: true,
			Raw:          req.Excerpt,
		},
	}

	page := content.NewSinglePage(name)
	page.Spec = spec

	if err := createExtension(c.Request.Context(), page); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to create page"})
		return
	}

	c.JSON(http.StatusCreated, convertPageToHaloFormat(*page))
}

func UpdatePage(c *gin.Context) {
	name := c.Param("id")

	page, err := getSinglePage(c.Request.Context(), name)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "page not found"})
		return
	}

	var req PageRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	page.Spec.Title = req.Title
	page.Spec.Slug = req.Slug
	page.Spec.AllowComment = req.AllowComment

	if req.Status == "PUBLISHED" && !page.Spec.Publish {
		page.Spec.Publish = true
		now := time.Now()
		page.Spec.PublishTime = &now
	}

	if err := updateExtension(c.Request.Context(), page); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, convertPageToHaloFormat(*page))
}

func DeletePage(c *gin.Context) {
	name := c.Param("id")

	gvk := resource.GroupVersionKind{
		Group:   content.SinglePageGroup,
		Version: content.SinglePageVersion,
		Kind:    content.SinglePageKind,
	}

	if err := deleteExtension(c.Request.Context(), name, gvk); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusNoContent, nil)
}

func PublishPage(c *gin.Context) {
	name := c.Param("id")

	page, err := getSinglePage(c.Request.Context(), name)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "page not found"})
		return
	}

	page.Spec.Publish = true
	now := time.Now()
	page.Spec.PublishTime = &now

	if err := updateExtension(c.Request.Context(), page); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, convertPageToHaloFormat(*page))
}

func UnpublishPage(c *gin.Context) {
	name := c.Param("id")

	page, err := getSinglePage(c.Request.Context(), name)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "page not found"})
		return
	}

	page.Spec.Publish = false

	if err := updateExtension(c.Request.Context(), page); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, convertPageToHaloFormat(*page))
}

func PatchPage(c *gin.Context) {
	name := c.Param("id")

	page, err := getSinglePage(c.Request.Context(), name)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "page not found"})
		return
	}

	var patch map[string]interface{}
	if err := c.ShouldBindJSON(&patch); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if spec, ok := patch["spec"].(map[string]interface{}); ok {
		if title, ok := spec["title"].(string); ok {
			page.Spec.Title = title
		}
		if slug, ok := spec["slug"].(string); ok {
			page.Spec.Slug = slug
		}
	}

	if err := updateExtension(c.Request.Context(), page); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, convertPageToHaloFormat(*page))
}

func GetPageHeadContent(c *gin.Context) {
	name := c.Param("id")

	page, err := getSinglePage(c.Request.Context(), name)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "page not found"})
		return
	}

	if page.Spec.HeadSnapshot == "" {
		c.JSON(http.StatusOK, gin.H{"content": ""})
		return
	}

	snap, err := getSnapshot(c.Request.Context(), page.Spec.HeadSnapshot)
	if err != nil {
		c.JSON(http.StatusOK, gin.H{"content": ""})
		return
	}

	c.JSON(http.StatusOK, gin.H{"content": snap.Spec.Content})
}

func GetPageReleaseContent(c *gin.Context) {
	name := c.Param("id")

	page, err := getSinglePage(c.Request.Context(), name)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "page not found"})
		return
	}

	if page.Spec.ReleaseSnapshot == "" {
		c.JSON(http.StatusOK, gin.H{"content": ""})
		return
	}

	snap, err := getSnapshot(c.Request.Context(), page.Spec.ReleaseSnapshot)
	if err != nil {
		c.JSON(http.StatusOK, gin.H{"content": ""})
		return
	}

	c.JSON(http.StatusOK, gin.H{"content": snap.Spec.Content})
}

func UpdatePageContent(c *gin.Context) {
	name := c.Param("id")

	page, err := getSinglePage(c.Request.Context(), name)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "page not found"})
		return
	}

	var req struct {
		Content string `json:"content"`
		RawType string `json:"rawType"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	snapName := fmt.Sprintf("snap-%d", time.Now().UnixNano())
	snap := content.NewSnapshot(snapName)
	snap.Spec = content.SnapshotSpec{
		Content:   req.Content,
		RawType:   req.RawType,
		Owner:     page.Spec.Owner,
	}

	if err := createExtension(c.Request.Context(), snap); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to create snapshot"})
		return
	}

	page.Spec.HeadSnapshot = snapName

	if err := updateExtension(c.Request.Context(), page); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, convertPageToHaloFormat(*page))
}

func ListPageSnapshots(c *gin.Context) {
	_ = c.Param("id")

	opts := resource.ListOptions{
		Page:     parseIntQuery(c, "page", 1),
		PageSize: parseIntQuery(c, "size", 20),
	}

	snaps, err := listSnapshots(c.Request.Context(), opts)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	items := make([]interface{}, 0)
	for _, snap := range snaps {
		items = append(items, map[string]interface{}{
			"apiVersion": content.SnapshotGroup + "/" + content.SnapshotVersion,
			"kind":       content.SnapshotKind,
			"metadata": map[string]interface{}{
				"name":              snap.Metadata.Name,
				"creationTimestamp": snap.Metadata.CreationTimestamp,
			},
			"spec": map[string]interface{}{
				"rawType": snap.Spec.RawType,
				"owner":   snap.Spec.Owner,
			},
		})
	}

	c.JSON(http.StatusOK, gin.H{
		"items": items,
		"total": len(items),
	})
}

func RevertPageContent(c *gin.Context) {
	name := c.Param("id")

	page, err := getSinglePage(c.Request.Context(), name)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "page not found"})
		return
	}

	var req struct {
		SnapshotName string `json:"snapshotName"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	page.Spec.HeadSnapshot = req.SnapshotName

	if err := updateExtension(c.Request.Context(), page); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, convertPageToHaloFormat(*page))
}

func convertPageToHaloFormat(page content.SinglePage) map[string]interface{} {
	status := "DRAFT"
	if page.Spec.Publish {
		status = "PUBLISHED"
	}

	return map[string]interface{}{
		"apiVersion": content.SinglePageGroup + "/" + content.SinglePageVersion,
		"kind":       content.SinglePageKind,
		"metadata": map[string]interface{}{
			"name":              page.Metadata.Name,
			"creationTimestamp": page.Metadata.CreationTimestamp,
			"labels":            page.Metadata.Labels,
		},
		"spec": map[string]interface{}{
			"title":        page.Spec.Title,
			"slug":         page.Spec.Slug,
			"publish":      page.Spec.Publish,
			"publishTime":  page.Spec.PublishTime,
			"allowComment": page.Spec.AllowComment,
			"excerpt":      page.Spec.Excerpt,
		},
		"status": map[string]interface{}{
			"phase":     status,
			"permalink": page.Status.Permalink,
		},
	}
}
