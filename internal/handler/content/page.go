package content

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
	"openolah/internal/handler/shared"
	"openolah/internal/service"
)

type PageController struct {
	pageService    service.PageService
	snapshotService service.SnapshotService
	userService    service.UserService
}

func NewPageController(pageService service.PageService, snapshotService service.SnapshotService, userService service.UserService) *PageController {
	return &PageController{
		pageService:    pageService,
		snapshotService: snapshotService,
		userService:    userService,
	}
}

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

type fieldSelectorItem struct {
	Field    string
	Value    string
	NotEqual bool
}

func (c *PageController) ListPages(ctx *gin.Context) {
	opts := resource.ListOptions{
		Page:     shared.ParseIntQuery(ctx, "page", 1),
		PageSize: shared.ParseIntQuery(ctx, "size", 20),
		Labels:   parseLabelSelector(ctx.Query("labelSelector")),
	}

	keyword := ctx.Query("keyword")
	visible := ctx.Query("visible")
	contributor := ctx.Query("contributor")
	fieldSelectorRaw := ctx.QueryArray("fieldSelector")

	fieldSelectors := parseFieldSelector(fieldSelectorRaw)

	totalCount, err := c.pageService.CountPages(ctx.Request.Context(), opts)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	pages, err := c.pageService.ListPages(ctx.Request.Context(), opts)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	items := make([]interface{}, 0, len(pages))
	for _, page := range pages {
		if !matchFieldSelectors(page, fieldSelectors) {
			continue
		}
		if keyword != "" && !strings.Contains(strings.ToLower(page.Spec.Title), strings.ToLower(keyword)) {
			continue
		}
		if visible != "" && string(page.Spec.Visible) != visible {
			continue
		}
		if contributor != "" && page.Spec.Owner != contributor {
			continue
		}

		item, err := c.convertToListedSinglePage(ctx.Request.Context(), page)
		if err != nil {
			items = append(items, convertPageToHaloFormat(page))
			continue
		}
		items = append(items, item)
	}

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

	ctx.JSON(http.StatusOK, gin.H{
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

func (c *PageController) GetPage(ctx *gin.Context) {
	name := ctx.Param("id")

	page, err := c.pageService.GetPage(ctx.Request.Context(), name)
	if err != nil {
		ctx.JSON(http.StatusNotFound, gin.H{"error": "page not found"})
		return
	}

	ctx.JSON(http.StatusOK, convertPageToHaloFormat(*page))
}

func (c *PageController) CreatePage(ctx *gin.Context) {
	var req SinglePageRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if req.Page == nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "page is required"})
		return
	}

	spec := req.Page.Spec
	if spec == nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "page.spec is required"})
		return
	}

	username, _ := ctx.Get("username")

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
	if _, ok := page.Metadata.Annotations[content.PostLabelPreferredEditor]; !ok {
		page.Metadata.Annotations[content.PostLabelPreferredEditor] = "default"
	}

	if err := c.pageService.CreatePage(ctx.Request.Context(), page); err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": "failed to create page"})
		return
	}

	ctx.JSON(http.StatusCreated, convertPageToHaloFormat(*page))
}

func (c *PageController) UpdatePage(ctx *gin.Context) {
	name := ctx.Param("id")

	page, err := c.pageService.GetPage(ctx.Request.Context(), name)
	if err != nil {
		ctx.JSON(http.StatusNotFound, gin.H{"error": "page not found"})
		return
	}

	var body map[string]interface{}
	if err := ctx.ShouldBindJSON(&body); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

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
		if excerpt, ok := spec["excerpt"].(map[string]interface{}); ok {
			if auto, ok := excerpt["autoGenerate"].(bool); ok {
				page.Spec.Excerpt.AutoGenerate = auto
			}
			if raw, ok := excerpt["raw"].(string); ok {
				page.Spec.Excerpt.Raw = raw
			}
		}
	}

	if metadata, ok := body["metadata"].(map[string]interface{}); ok {
		if version, ok := metadata["version"].(float64); ok {
			page.Metadata.Version = int64(version)
		}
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

	if err := c.pageService.UpdatePage(ctx.Request.Context(), page); err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, convertPageToHaloFormat(*page))
}

func (c *PageController) PatchPage(ctx *gin.Context) {
	name := ctx.Param("id")

	page, err := c.pageService.GetPage(ctx.Request.Context(), name)
	if err != nil {
		ctx.JSON(http.StatusNotFound, gin.H{"error": "page not found"})
		return
	}

	var patch map[string]interface{}
	if err := ctx.ShouldBindJSON(&patch); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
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

	if err := c.pageService.UpdatePage(ctx.Request.Context(), page); err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, convertPageToHaloFormat(*page))
}

func (c *PageController) DeletePage(ctx *gin.Context) {
	name := ctx.Param("id")

	if err := c.pageService.DeletePage(ctx.Request.Context(), name); err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(http.StatusNoContent, nil)
}

func (c *PageController) GetPageSnapshotContent(ctx *gin.Context) {
	name := ctx.Param("id")
	snapshotName := ctx.Query("snapshotName")
	if snapshotName == "" {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "snapshotName query parameter is required"})
		return
	}

	page, err := c.pageService.GetPage(ctx.Request.Context(), name)
	if err != nil {
		ctx.JSON(http.StatusNotFound, gin.H{"error": "page not found"})
		return
	}

	snap, err := c.snapshotService.GetSnapshot(ctx.Request.Context(), snapshotName)
	if err != nil {
		ctx.JSON(http.StatusNotFound, gin.H{"error": "snapshot not found"})
		return
	}

	if snap.Spec.SubjectRef.Name != name && snap.Spec.SubjectRef.Name != "" {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "snapshot does not belong to this page"})
	}

	_ = page

	ctx.JSON(http.StatusOK, shared.ContentWrapper(
		snap.Metadata.Name, snap.Spec.RawContent, snap.Spec.Content, snap.Spec.RawType,
	))
}

func (c *PageController) convertToListedSinglePage(ctx context.Context, page content.SinglePage) (map[string]interface{}, error) {
	pageMap := convertPageToHaloFormat(page)

	ownerName := page.Spec.Owner
	owner := map[string]interface{}{
		"name":        ownerName,
		"displayName": ownerName,
		"avatar":      "",
	}
	contributors := []map[string]interface{}{owner}

	if ownerName != "" && c.userService != nil {
		user, err := c.userService.GetUser(ctx, ownerName)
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
			"version":           page.Metadata.Version,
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
