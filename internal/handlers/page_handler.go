package handlers

import (
	"context"
	"fmt"
	"net/http"
	"strings"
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

// SinglePageRequest matches the frontend request format
type SinglePageRequest struct {
	Content *ContentUpdateParam `json:"content"`
	Page    *SinglePagePayload  `json:"page"`
}

type ContentUpdateParam struct {
	Raw     string `json:"raw"`
	Content string `json:"content"`
	RawType string `json:"rawType"`
	Version int    `json:"version,omitempty"`
}

type SinglePagePayload struct {
	APIVersion string                 `json:"apiVersion"`
	Kind       string                 `json:"kind"`
	Metadata   *SinglePageMetadata    `json:"metadata"`
	Spec       map[string]interface{} `json:"spec"`
}

type SinglePageMetadata struct {
	Name        string            `json:"name"`
	Labels      map[string]string `json:"labels,omitempty"`
	Annotations map[string]string `json:"annotations,omitempty"`
}

func ListPages(c *gin.Context) {
	opts := resource.ListOptions{
		Page:     parseIntQuery(c, "page", 1),
		PageSize: parseIntQuery(c, "size", 20),
		Labels:   parseLabelSelector(c.Query("labelSelector")),
	}

	keyword := c.Query("keyword")
	visible := c.Query("visible")
	contributor := c.Query("contributor")
	fieldSelectorRaw := c.QueryArray("fieldSelector")

	// Parse fieldSelectors: "spec.slug=about" or "metadata.name!=foo"
	fieldSelectors := parseFieldSelector(fieldSelectorRaw)

	gvk := resource.GroupVersionKind{
		Group:   content.SinglePageGroup,
		Version: content.SinglePageVersion,
		Kind:    content.SinglePageKind,
	}

	totalCount, err := extClient.Count(c.Request.Context(), gvk, opts)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	pages, err := listSinglePages(c.Request.Context(), opts)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	items := make([]interface{}, 0, len(pages))
	for _, page := range pages {
		// filter by fieldSelector
		if !matchFieldSelectors(page, fieldSelectors) {
			continue
		}
		// filter by keyword (search on title)
		if keyword != "" && !strings.Contains(strings.ToLower(page.Spec.Title), strings.ToLower(keyword)) {
			continue
		}
		// filter by visible
		if visible != "" && string(page.Spec.Visible) != visible {
			continue
		}
		// filter by contributor
		if contributor != "" && page.Spec.Owner != contributor {
			continue
		}

		item, err := convertToListedSinglePage(c.Request.Context(), page)
		if err != nil {
			items = append(items, convertPageToHaloFormat(page))
			continue
		}
		items = append(items, item)
	}

	// Use in-memory filtered count when fieldSelectors are present
	filteredTotal := int64(len(items))
	if len(fieldSelectors) > 0 || keyword != "" || visible != "" || contributor != "" {
		totalCount = filteredTotal
	}

	page := opts.Page
	size := opts.PageSize
	hasNext := page*size < int(totalCount)
	hasPrevious := page > 1
	totalPages := int(totalCount) / size
	if int(totalCount)%size > 0 {
		totalPages++
	}

	c.JSON(http.StatusOK, gin.H{
		"items":       items,
		"total":       totalCount,
		"page":        page,
		"size":        size,
		"hasNext":     hasNext,
		"hasPrevious": hasPrevious,
		"first":       page == 1,
		"last":        !hasNext,
		"totalPages":  totalPages,
	})
}

// fieldSelectorItem represents a parsed field selector like "spec.slug=about" or "metadata.name!=foo"
type fieldSelectorItem struct {
	Field    string
	Value    string
	NotEqual bool
}

func parseFieldSelector(raw []string) []fieldSelectorItem {
	var result []fieldSelectorItem
	for _, r := range raw {
		if r == "" {
			continue
		}
		notEqual := false
		val := r
		if strings.Contains(r, "!=") {
			notEqual = true
			parts := strings.SplitN(r, "!=", 2)
			result = append(result, fieldSelectorItem{
				Field:    parts[0],
				Value:    parts[1],
				NotEqual: notEqual,
			})
			continue
		}
		parts := strings.SplitN(val, "=", 2)
		if len(parts) == 2 {
			result = append(result, fieldSelectorItem{
				Field: parts[0],
				Value: parts[1],
			})
		}
	}
	return result
}

func matchFieldSelectors(page content.SinglePage, selectors []fieldSelectorItem) bool {
	for _, sel := range selectors {
		var actualValue string
		switch sel.Field {
		case "spec.slug":
			actualValue = page.Spec.Slug
		case "metadata.name":
			actualValue = page.Metadata.Name
		default:
			// unknown field, skip filter
			continue
		}
		if sel.NotEqual {
			if actualValue == sel.Value {
				return false
			}
		} else {
			if actualValue != sel.Value {
				return false
			}
		}
	}
	return true
}

func parseLabelSelector(selector string) map[string]string {
	labels := make(map[string]string)
	if selector == "" {
		return labels
	}
	pairs := strings.Split(selector, ",")
	for _, pair := range pairs {
		pair = strings.TrimSpace(pair)
		if pair == "" {
			continue
		}
		parts := strings.SplitN(pair, "=", 2)
		if len(parts) == 2 {
			labels[parts[0]] = parts[1]
		}
	}
	return labels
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

func getStringFromSpec(spec map[string]interface{}, key string) string {
	if v, ok := spec[key]; ok {
		if s, ok := v.(string); ok {
			return s
		}
	}
	return ""
}

func getBoolFromSpec(spec map[string]interface{}, key string, defaultValue bool) bool {
	if v, ok := spec[key]; ok {
		if b, ok := v.(bool); ok {
			return b
		}
	}
	return defaultValue
}

func getFloatFromSpec(spec map[string]interface{}, key string, defaultValue float64) float64 {
	if v, ok := spec[key]; ok {
		if f, ok := v.(float64); ok {
			return f
		}
	}
	return defaultValue
}

func getExcerptFromSpec(spec map[string]interface{}) content.PostExcerpt {
	excerpt := content.PostExcerpt{AutoGenerate: true}
	if v, ok := spec["excerpt"]; ok {
		if m, ok := v.(map[string]interface{}); ok {
			if auto, ok := m["autoGenerate"].(bool); ok {
				excerpt.AutoGenerate = auto
			}
			if raw, ok := m["raw"].(string); ok {
				excerpt.Raw = raw
			}
		}
	}
	return excerpt
}

func CreatePage(c *gin.Context) {
	var req SinglePageRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if req.Page == nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "page is required"})
		return
	}

	spec := req.Page.Spec
	if spec == nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "page.spec is required"})
		return
	}

	username, _ := c.Get("username")

	name := req.Page.Metadata.Name
	if name == "" {
		name = uuid.New().String()
	}

	publish := getBoolFromSpec(spec, "publish", false)
	var publishTime *time.Time
	if publish {
		now := time.Now()
		publishTime = &now
	}

	visibleStr := getStringFromSpec(spec, "visible")
	visible := content.VisiblePublic
	if visibleStr == "PRIVATE" {
		visible = content.VisiblePrivate
	} else if visibleStr == "INTERNAL" {
		visible = content.VisibleInternal
	}

	pageSpec := content.SinglePageSpec{
		Title:        getStringFromSpec(spec, "title"),
		Slug:         getStringFromSpec(spec, "slug"),
		Owner:        fmt.Sprintf("%v", username),
		Template:     getStringFromSpec(spec, "template"),
		Cover:        getStringFromSpec(spec, "cover"),
		Deleted:      false,
		Publish:      publish,
		PublishTime:  publishTime,
		Pinned:       getBoolFromSpec(spec, "pinned", false),
		AllowComment: getBoolFromSpec(spec, "allowComment", true),
		Visible:      visible,
		Priority:     int(getFloatFromSpec(spec, "priority", 0)),
		Excerpt:      getExcerptFromSpec(spec),
	}

	page := content.NewSinglePage(name)
	page.Spec = pageSpec

	// Set labels for filtering
	page.Metadata.Labels[content.PostLabelDeleted] = "false"
	if publish {
		page.Metadata.Labels[content.PostLabelPublished] = "true"
	} else {
		page.Metadata.Labels[content.PostLabelPublished] = "false"
	}
	if owner := fmt.Sprintf("%v", username); owner != "" && owner != "<nil>" {
		page.Metadata.Labels[content.PostLabelOwner] = owner
	}
	page.Metadata.Labels[content.PostLabelVisible] = string(visible)

	if req.Page.Metadata != nil && len(req.Page.Metadata.Annotations) > 0 {
		page.Metadata.Annotations = req.Page.Metadata.Annotations
	}
	// Always ensure preferred-editor annotation is set for the editor to work
	if _, ok := page.Metadata.Annotations[content.PostLabelPreferredEditor]; !ok {
		page.Metadata.Annotations[content.PostLabelPreferredEditor] = "default"
	}

	if err := createExtension(c.Request.Context(), page); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to create page"})
		return
	}

	// Handle content: create a snapshot if content is provided
	if req.Content != nil && req.Content.Content != "" {
		snapName := fmt.Sprintf("snap-%d", time.Now().UnixNano())
		snap := content.NewSnapshot(snapName)
		snap.Spec = content.SnapshotSpec{
			SubjectRef: content.Ref{
				Group:   content.SinglePageGroup,
				Version: content.SinglePageVersion,
				Kind:    content.SinglePageKind,
				Name:    name,
			},
			RawType:  req.Content.RawType,
			RawContent: req.Content.Raw,
			Content:  req.Content.Content,
			Owner:    fmt.Sprintf("%v", username),
		}

		if err := createExtension(c.Request.Context(), snap); err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to create snapshot"})
			return
		}

		page.Spec.HeadSnapshot = snapName
		page.Spec.BaseSnapshot = snapName

		if publish {
			page.Spec.ReleaseSnapshot = snapName
		}

		if err := updateExtension(c.Request.Context(), page); err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to update page with snapshot"})
			return
		}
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
		page.Metadata.Labels[content.PostLabelPublished] = "true"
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
	page.Metadata.Labels[content.PostLabelPublished] = "true"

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
	page.Metadata.Labels[content.PostLabelPublished] = "false"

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

// UpdatePageFull handles PUT from content API — accepts full SinglePage JSON
func UpdatePageFull(c *gin.Context) {
	name := c.Param("id")

	page, err := getSinglePage(c.Request.Context(), name)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "page not found"})
		return
	}

	var body map[string]interface{}
	if err := c.ShouldBindJSON(&body); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// Update spec
	if spec, ok := body["spec"].(map[string]interface{}); ok {
		if title, ok := spec["title"].(string); ok {
			page.Spec.Title = title
		}
		if slug, ok := spec["slug"].(string); ok {
			page.Spec.Slug = slug
		}
		if cover, ok := spec["cover"].(string); ok {
			page.Spec.Cover = cover
		}
		if template, ok := spec["template"].(string); ok {
			page.Spec.Template = template
		}
		if publish, ok := spec["publish"].(bool); ok {
			page.Spec.Publish = publish
			if publish {
				page.Metadata.Labels[content.PostLabelPublished] = "true"
				now := time.Now()
				if page.Spec.PublishTime == nil {
					page.Spec.PublishTime = &now
				}
			} else {
				page.Metadata.Labels[content.PostLabelPublished] = "false"
			}
		}
		if allowComment, ok := spec["allowComment"].(bool); ok {
			page.Spec.AllowComment = allowComment
		}
		if pinned, ok := spec["pinned"].(bool); ok {
			page.Spec.Pinned = pinned
		}
		if priority, ok := spec["priority"].(float64); ok {
			page.Spec.Priority = int(priority)
		}
		if visibleStr, ok := spec["visible"].(string); ok {
			page.Spec.Visible = content.VisibleEnum(visibleStr)
			page.Metadata.Labels[content.PostLabelVisible] = visibleStr
		}
		if deleted, ok := spec["deleted"].(bool); ok {
			page.Spec.Deleted = deleted
			if deleted {
				page.Metadata.Labels[content.PostLabelDeleted] = "true"
			} else {
				page.Metadata.Labels[content.PostLabelDeleted] = "false"
			}
		}
		// excerpt
		if excerpt, ok := spec["excerpt"].(map[string]interface{}); ok {
			if auto, ok := excerpt["autoGenerate"].(bool); ok {
				page.Spec.Excerpt.AutoGenerate = auto
			}
			if raw, ok := excerpt["raw"].(string); ok {
				page.Spec.Excerpt.Raw = raw
			}
		}
	}

	// Update metadata
	if metadata, ok := body["metadata"].(map[string]interface{}); ok {
		if labels, ok := metadata["labels"].(map[string]interface{}); ok {
			for k, v := range labels {
				if vs, ok := v.(string); ok {
					page.Metadata.Labels[k] = vs
				}
			}
		}
		if annotations, ok := metadata["annotations"].(map[string]interface{}); ok {
			if page.Metadata.Annotations == nil {
				page.Metadata.Annotations = make(map[string]string)
			}
			for k, v := range annotations {
				if vs, ok := v.(string); ok {
					page.Metadata.Annotations[k] = vs
				}
			}
		}
	}

	if err := updateExtension(c.Request.Context(), page); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, convertPageToHaloFormat(*page))
}

// ContentWrapper matches Halo's ContentWrapper DTO
func contentWrapper(snapshotName, raw, contentStr, rawType string) map[string]interface{} {
	return map[string]interface{}{
		"snapshotName": snapshotName,
		"raw":          raw,
		"content":      contentStr,
		"rawType":      rawType,
	}
}

func GetPageHeadContent(c *gin.Context) {
	name := c.Param("id")

	page, err := getSinglePage(c.Request.Context(), name)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "page not found"})
		return
	}

	if page.Spec.HeadSnapshot == "" {
		c.JSON(http.StatusOK, contentWrapper("", "", "", ""))
		return
	}

	snap, err := getSnapshot(c.Request.Context(), page.Spec.HeadSnapshot)
	if err != nil {
		c.JSON(http.StatusOK, contentWrapper("", "", "", ""))
		return
	}

	c.JSON(http.StatusOK, contentWrapper(
		snap.Metadata.Name, snap.Spec.RawContent, snap.Spec.Content, snap.Spec.RawType,
	))
}

func GetPageReleaseContent(c *gin.Context) {
	name := c.Param("id")

	page, err := getSinglePage(c.Request.Context(), name)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "page not found"})
		return
	}

	if page.Spec.ReleaseSnapshot == "" {
		c.JSON(http.StatusOK, contentWrapper("", "", "", ""))
		return
	}

	snap, err := getSnapshot(c.Request.Context(), page.Spec.ReleaseSnapshot)
	if err != nil {
		c.JSON(http.StatusOK, contentWrapper("", "", "", ""))
		return
	}

	c.JSON(http.StatusOK, contentWrapper(
		snap.Metadata.Name, snap.Spec.RawContent, snap.Spec.Content, snap.Spec.RawType,
	))
}

// GetPageSnapshotContent handles GET /singlepages/:id/content?snapshotName=...
func GetPageSnapshotContent(c *gin.Context) {
	name := c.Param("id")
	snapshotName := c.Query("snapshotName")
	if snapshotName == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "snapshotName query parameter is required"})
		return
	}

	page, err := getSinglePage(c.Request.Context(), name)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "page not found"})
		return
	}

	snap, err := getSnapshot(c.Request.Context(), snapshotName)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "snapshot not found"})
		return
	}

	// Verify this snapshot belongs to this page
	if snap.Spec.SubjectRef.Name != name && snap.Spec.SubjectRef.Name != "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "snapshot does not belong to this page"})
	}

	_ = page

	c.JSON(http.StatusOK, contentWrapper(
		snap.Metadata.Name, snap.Spec.RawContent, snap.Spec.Content, snap.Spec.RawType,
	))
}

func UpdatePageContent(c *gin.Context) {
	name := c.Param("id")

	page, err := getSinglePage(c.Request.Context(), name)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "page not found"})
		return
	}

	var req ContentUpdateParam
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	username, _ := c.Get("username")
	owner := fmt.Sprintf("%v", username)

	snapName := uuid.New().String()
	snap := content.NewSnapshot(snapName)
	now := time.Now()
	snap.Spec = content.SnapshotSpec{
		SubjectRef: content.Ref{
			Group:   content.SinglePageGroup,
			Version: content.SinglePageVersion,
			Kind:    content.SinglePageKind,
			Name:    name,
		},
		RawContent:    req.Raw,
		Content:       req.Content,
		RawType:       req.RawType,
		Owner:         owner,
		LastModifyTime: &now,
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
	name := c.Param("id")

	page, err := getSinglePage(c.Request.Context(), name)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "page not found"})
		return
	}

	opts := resource.ListOptions{
		Page:     parseIntQuery(c, "page", 1),
		PageSize: parseIntQuery(c, "size", 100),
	}

	snaps, err := listSnapshots(c.Request.Context(), opts)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	// Filter snapshots that belong to this page
	items := make([]interface{}, 0)
	for _, snap := range snaps {
		if snap.Spec.SubjectRef.Name != name {
			continue
		}
		items = append(items, map[string]interface{}{
			"metadata": map[string]interface{}{
				"name":              snap.Metadata.Name,
				"creationTimestamp": snap.Metadata.CreationTimestamp,
				"labels":            snap.Metadata.Labels,
				"annotations":       snap.Metadata.Annotations,
			},
			"spec": map[string]interface{}{
				"owner":        snap.Spec.Owner,
				"modifyTime":   snap.Spec.LastModifyTime,
			},
		})
	}

	_ = page
	c.JSON(http.StatusOK, items)
}

// RevertPageContent handles PUT /singlepages/:id/revert-content
// Creates a new snapshot from the specified snapshot's content and sets it as head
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

	// No-op if already at this snapshot
	if page.Spec.HeadSnapshot == req.SnapshotName {
		c.JSON(http.StatusOK, convertPageToHaloFormat(*page))
		return
	}

	// Fetch the target snapshot
	snap, err := getSnapshot(c.Request.Context(), req.SnapshotName)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "snapshot not found"})
		return
	}

	username, _ := c.Get("username")
	owner := fmt.Sprintf("%v", username)

	// Create a new snapshot from the reverted content
	newSnapName := uuid.New().String()
	newSnap := content.NewSnapshot(newSnapName)
	now := time.Now()
	newSnap.Spec = content.SnapshotSpec{
		SubjectRef: content.Ref{
			Group:   content.SinglePageGroup,
			Version: content.SinglePageVersion,
			Kind:    content.SinglePageKind,
			Name:    name,
		},
		RawContent:    snap.Spec.RawContent,
		Content:       snap.Spec.Content,
		RawType:       snap.Spec.RawType,
		Owner:         owner,
		LastModifyTime: &now,
	}

	if err := createExtension(c.Request.Context(), newSnap); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to create snapshot"})
		return
	}

	page.Spec.HeadSnapshot = newSnapName

	if err := updateExtension(c.Request.Context(), page); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, convertPageToHaloFormat(*page))
}

// DeletePageContent handles DELETE /singlepages/:id/content?snapshotName=...
func DeletePageContent(c *gin.Context) {
	name := c.Param("id")
	snapshotName := c.Query("snapshotName")
	if snapshotName == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "snapshotName query parameter is required"})
		return
	}

	page, err := getSinglePage(c.Request.Context(), name)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "page not found"})
		return
	}

	// Cannot delete base snapshot
	if page.Spec.BaseSnapshot == snapshotName {
		c.JSON(http.StatusBadRequest, gin.H{"error": "the first snapshot cannot be deleted"})
		return
	}

	// Cannot delete release snapshot
	if page.Spec.ReleaseSnapshot == snapshotName {
		c.JSON(http.StatusBadRequest, gin.H{"error": "the snapshot to delete is the release snapshot, please revert to another snapshot first"})
		return
	}

	// If deleting head snapshot, revert head to release
	if page.Spec.HeadSnapshot == snapshotName {
		page.Spec.HeadSnapshot = page.Spec.ReleaseSnapshot
		if err := updateExtension(c.Request.Context(), page); err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
	}

	// Delete the snapshot
	gvk := resource.GroupVersionKind{
		Group:   content.SnapshotGroup,
		Version: content.SnapshotVersion,
		Kind:    content.SnapshotKind,
	}
	if err := deleteExtension(c.Request.Context(), snapshotName, gvk); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	// Return restored content from base snapshot
	baseSnap, err := getSnapshot(c.Request.Context(), page.Spec.BaseSnapshot)
	if err != nil {
		c.JSON(http.StatusOK, contentWrapper("", "", "", ""))
		return
	}

	c.JSON(http.StatusOK, contentWrapper(
		baseSnap.Metadata.Name, baseSnap.Spec.RawContent, baseSnap.Spec.Content, baseSnap.Spec.RawType,
	))
}

func convertToListedSinglePage(ctx context.Context, page content.SinglePage) (map[string]interface{}, error) {
	pageMap := convertPageToHaloFormat(page)

	// resolve owner / contributors
	ownerName := page.Spec.Owner
	owner := map[string]interface{}{
		"name":        ownerName,
		"displayName": ownerName,
		"avatar":      "",
	}
	contributors := []map[string]interface{}{owner}

	if ownerName != "" {
		user, err := getUser(ctx, ownerName)
		if err == nil {
			displayName := user.Spec.DisplayName
			if displayName == "" {
				displayName = ownerName
			}
			owner = map[string]interface{}{
				"name":        user.Metadata.Name,
				"displayName": displayName,
				"avatar":      user.Spec.Avatar,
			}
			contributors = []map[string]interface{}{owner}
		}
	}

	result := map[string]interface{}{
		"page":         pageMap,
		"contributors": contributors,
		"owner":        owner,
		"stats": map[string]interface{}{
			"upvote":          0,
			"visit":           0,
			"comment":         0,
			"approvedComment": 0,
		},
	}

	return result, nil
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
			"annotations":       page.Metadata.Annotations,
		},
		"spec": map[string]interface{}{
			"title":           page.Spec.Title,
			"slug":            page.Spec.Slug,
			"headSnapshot":    page.Spec.HeadSnapshot,
			"releaseSnapshot": page.Spec.ReleaseSnapshot,
			"baseSnapshot":    page.Spec.BaseSnapshot,
			"publish":         page.Spec.Publish,
			"publishTime":     page.Spec.PublishTime,
			"allowComment":    page.Spec.AllowComment,
			"excerpt":         page.Spec.Excerpt,
			"cover":           page.Spec.Cover,
			"template":        page.Spec.Template,
			"visible":         page.Spec.Visible,
			"pinned":          page.Spec.Pinned,
			"priority":        page.Spec.Priority,
			"owner":           page.Spec.Owner,
			"deleted":         page.Spec.Deleted,
		},
		"status": map[string]interface{}{
			"phase":           status,
			"permalink":       page.Status.Permalink,
			"excerpt":         page.Status.Excerpt,
			"inProgress":      page.Status.InProgress,
			"commentsCount":   page.Status.CommentsCount,
			"contributors":    page.Status.Contributors,
			"lastModifyTime":  page.Status.LastModifyTime,
			"observedVersion": page.Status.ObservedVersion,
		},
	}
}
