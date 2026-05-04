package console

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
	client         resource.ExtensionClient
}

func NewPageController(pageService service.PageService, snapshotService service.SnapshotService, userService service.UserService, client resource.ExtensionClient) *PageController {
	return &PageController{
		pageService:    pageService,
		snapshotService: snapshotService,
		userService:    userService,
		client:         client,
	}
}

type SinglePageRequest struct {
	Content *shared.ContentUpdateParam `json:"content"`
	Page    *SinglePagePayload         `json:"page"`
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

	rawContent := ""
	rawType := "HTML"
	pageContent := ""
	if req.Content != nil {
		rawContent = req.Content.Raw
		rawType = req.Content.RawType
		if rawType == "" {
			rawType = "HTML"
		}
		pageContent = req.Content.Content
	}

	snapName := uuid.New().String()
	snap := content.NewSnapshot(snapName)
	snap.Spec = content.SnapshotSpec{
		SubjectRef: content.Ref{
			Group:   content.SinglePageGroup,
			Version: content.SinglePageVersion,
			Kind:    content.SinglePageKind,
			Name:    name,
		},
		RawType:     rawType,
		RawContent:  rawContent,
		Content:     pageContent,
		Owner:       fmt.Sprintf("%v", username),
	}

	if err := c.client.Create(ctx.Request.Context(), snap); err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": "failed to create snapshot"})
		return
	}

	page.Spec.HeadSnapshot = snapName
	page.Spec.BaseSnapshot = snapName

	if publish {
		page.Spec.ReleaseSnapshot = snapName
	}

	if err := c.pageService.UpdatePage(ctx.Request.Context(), page); err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": "failed to update page with snapshot"})
		return
	}

	ctx.JSON(http.StatusCreated, convertPageToHaloFormat(*page))
}

func (c *PageController) UpdatePageFull(ctx *gin.Context) {
	name := ctx.Param("id")

	existingPage, err := c.pageService.GetPage(ctx.Request.Context(), name)
	if err != nil {
		ctx.JSON(http.StatusNotFound, gin.H{"error": "page not found"})
		return
	}

	var req map[string]interface{}
	if err := ctx.ShouldBindJSON(&req); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if metadata, ok := req["metadata"].(map[string]interface{}); ok {
		if version, ok := metadata["version"].(float64); ok {
			existingPage.Metadata.Version = int64(version)
		}
		if annotations, ok := metadata["annotations"].(map[string]interface{}); ok {
			if existingPage.Metadata.Annotations == nil {
				existingPage.Metadata.Annotations = make(map[string]string)
			}
			for k, v := range annotations {
				if vs, ok := v.(string); ok {
					existingPage.Metadata.Annotations[k] = vs
				}
			}
		}
		if labels, ok := metadata["labels"].(map[string]interface{}); ok {
			if existingPage.Metadata.Labels == nil {
				existingPage.Metadata.Labels = make(map[string]string)
			}
			for k, v := range labels {
				if vs, ok := v.(string); ok {
					existingPage.Metadata.Labels[k] = vs
				}
			}
		}
	}

	if spec, ok := req["spec"].(map[string]interface{}); ok {
		if title, ok := spec["title"].(string); ok {
			existingPage.Spec.Title = title
		}
		if slug, ok := spec["slug"].(string); ok {
			existingPage.Spec.Slug = slug
		}
		if template, ok := spec["template"].(string); ok {
			existingPage.Spec.Template = template
		}
		if cover, ok := spec["cover"].(string); ok {
			existingPage.Spec.Cover = cover
		}
		if owner, ok := spec["owner"].(string); ok {
			existingPage.Spec.Owner = owner
		}
		if deleted, ok := spec["deleted"].(bool); ok {
			existingPage.Spec.Deleted = deleted
		}
		if publish, ok := spec["publish"].(bool); ok {
			if publish && !existingPage.Spec.Publish {
				now := time.Now()
				existingPage.Spec.PublishTime = &now
			}
			existingPage.Spec.Publish = publish
			if publish {
				existingPage.Metadata.Labels[content.PostLabelPublished] = "true"
			} else {
				existingPage.Metadata.Labels[content.PostLabelPublished] = "false"
			}
		}
		if pinned, ok := spec["pinned"].(bool); ok {
			existingPage.Spec.Pinned = pinned
		}
		if allowComment, ok := spec["allowComment"].(bool); ok {
			existingPage.Spec.AllowComment = allowComment
		}
		if visible, ok := spec["visible"].(string); ok {
			switch visible {
			case "PRIVATE":
				existingPage.Spec.Visible = content.VisiblePrivate
			case "INTERNAL":
				existingPage.Spec.Visible = content.VisibleInternal
			default:
				existingPage.Spec.Visible = content.VisiblePublic
			}
			existingPage.Metadata.Labels[content.PostLabelVisible] = visible
		}
		if priority, ok := spec["priority"].(float64); ok {
			existingPage.Spec.Priority = int(priority)
		}
		if headSnapshot, ok := spec["headSnapshot"].(string); ok {
			existingPage.Spec.HeadSnapshot = headSnapshot
		}
		if releaseSnapshot, ok := spec["releaseSnapshot"].(string); ok {
			existingPage.Spec.ReleaseSnapshot = releaseSnapshot
		}
		if baseSnapshot, ok := spec["baseSnapshot"].(string); ok {
			existingPage.Spec.BaseSnapshot = baseSnapshot
		}
		if excerpt, ok := spec["excerpt"].(map[string]interface{}); ok {
			if autoGen, ok := excerpt["autoGenerate"].(bool); ok {
				existingPage.Spec.Excerpt.AutoGenerate = autoGen
			}
			if raw, ok := excerpt["raw"].(string); ok {
				existingPage.Spec.Excerpt.Raw = raw
			}
		}
	}

	if err := c.pageService.UpdatePage(ctx.Request.Context(), existingPage); err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, convertPageToHaloFormat(*existingPage))
}

func (c *PageController) UpdatePage(ctx *gin.Context) {
	name := ctx.Param("id")

	page, err := c.pageService.GetPage(ctx.Request.Context(), name)
	if err != nil {
		ctx.JSON(http.StatusNotFound, gin.H{"error": "page not found"})
		return
	}

	var req struct {
		Title        string `json:"title"`
		Slug         string `json:"slug"`
		Content      string `json:"content"`
		Status       string `json:"status"`
		Thumbnail    string `json:"thumbnail"`
		Excerpt      string `json:"excerpt"`
		AllowComment bool   `json:"allowComment"`
	}
	if err := ctx.ShouldBindJSON(&req); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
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

func (c *PageController) PublishPage(ctx *gin.Context) {
	name := ctx.Param("id")

	page, err := c.pageService.GetPage(ctx.Request.Context(), name)
	if err != nil {
		ctx.JSON(http.StatusNotFound, gin.H{"error": "page not found"})
		return
	}

	page.Spec.Publish = true
	now := time.Now()
	page.Spec.PublishTime = &now
	page.Metadata.Labels[content.PostLabelPublished] = "true"

	// Set permalink
	if page.Status.Permalink == "" {
		page.Status.Permalink = fmt.Sprintf("/page/%s", page.Spec.Slug)
	}

	// Set excerpt if auto-generate is enabled
	if page.Spec.Excerpt.AutoGenerate && page.Status.Excerpt == "" {
		excerpt := c.generatePageExcerpt(ctx.Request.Context(), page)
		if excerpt != "" {
			page.Status.Excerpt = excerpt
		}
	}

	// Set phase
	page.Status.Phase = string(content.PostPhasePublished)

	if err := c.pageService.UpdatePage(ctx.Request.Context(), page); err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, convertPageToHaloFormat(*page))
}

func (c *PageController) UnpublishPage(ctx *gin.Context) {
	name := ctx.Param("id")

	page, err := c.pageService.GetPage(ctx.Request.Context(), name)
	if err != nil {
		ctx.JSON(http.StatusNotFound, gin.H{"error": "page not found"})
		return
	}

	page.Spec.Publish = false
	page.Metadata.Labels[content.PostLabelPublished] = "false"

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

	if metadata, ok := patch["metadata"].(map[string]interface{}); ok {
		if version, ok := metadata["version"].(float64); ok {
			page.Metadata.Version = int64(version)
		}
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

func (c *PageController) GetPageHeadContent(ctx *gin.Context) {
	name := ctx.Param("id")

	page, err := c.pageService.GetPage(ctx.Request.Context(), name)
	if err != nil {
		ctx.JSON(http.StatusNotFound, gin.H{"error": "page not found"})
		return
	}

	if page.Spec.HeadSnapshot == "" {
		ctx.JSON(http.StatusOK, shared.ContentWrapper("", "", "", ""))
		return
	}

	snap, err := c.snapshotService.GetSnapshot(ctx.Request.Context(), page.Spec.HeadSnapshot)
	if err != nil {
		ctx.JSON(http.StatusOK, shared.ContentWrapper("", "", "", ""))
		return
	}

	ctx.JSON(http.StatusOK, shared.ContentWrapper(
		snap.Metadata.Name, snap.Spec.RawContent, snap.Spec.Content, snap.Spec.RawType,
	))
}

func (c *PageController) GetPageReleaseContent(ctx *gin.Context) {
	name := ctx.Param("id")

	page, err := c.pageService.GetPage(ctx.Request.Context(), name)
	if err != nil {
		ctx.JSON(http.StatusNotFound, gin.H{"error": "page not found"})
		return
	}

	if page.Spec.ReleaseSnapshot == "" {
		ctx.JSON(http.StatusOK, shared.ContentWrapper("", "", "", ""))
		return
	}

	snap, err := c.snapshotService.GetSnapshot(ctx.Request.Context(), page.Spec.ReleaseSnapshot)
	if err != nil {
		ctx.JSON(http.StatusOK, shared.ContentWrapper("", "", "", ""))
		return
	}

	ctx.JSON(http.StatusOK, shared.ContentWrapper(
		snap.Metadata.Name, snap.Spec.RawContent, snap.Spec.Content, snap.Spec.RawType,
	))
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

func (c *PageController) UpdatePageContent(ctx *gin.Context) {
	name := ctx.Param("id")

	page, err := c.pageService.GetPage(ctx.Request.Context(), name)
	if err != nil {
		ctx.JSON(http.StatusNotFound, gin.H{"error": "page not found"})
		return
	}

	var req shared.ContentUpdateParam
	if err := ctx.ShouldBindJSON(&req); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	username, _ := ctx.Get("username")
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
		RawContent:     req.Raw,
		Content:        req.Content,
		RawType:        req.RawType,
		Owner:          owner,
		LastModifyTime: &now,
	}

	if err := c.client.Create(ctx.Request.Context(), snap); err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": "failed to create snapshot"})
		return
	}

	page.Spec.HeadSnapshot = snapName

	if err := c.pageService.UpdatePage(ctx.Request.Context(), page); err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, convertPageToHaloFormat(*page))
}

func (c *PageController) ListPageSnapshots(ctx *gin.Context) {
	name := ctx.Param("id")

	page, err := c.pageService.GetPage(ctx.Request.Context(), name)
	if err != nil {
		ctx.JSON(http.StatusNotFound, gin.H{"error": "page not found"})
		return
	}

	opts := resource.ListOptions{
		Page:     shared.ParseIntQuery(ctx, "page", 1),
		PageSize: shared.ParseIntQuery(ctx, "size", 100),
	}

	snaps, err := c.snapshotService.ListSnapshots(ctx.Request.Context(), opts)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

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
				"owner":      snap.Spec.Owner,
				"modifyTime": snap.Spec.LastModifyTime,
			},
		})
	}

	_ = page
	ctx.JSON(http.StatusOK, items)
}

func (c *PageController) RevertPageContent(ctx *gin.Context) {
	name := ctx.Param("id")

	page, err := c.pageService.GetPage(ctx.Request.Context(), name)
	if err != nil {
		ctx.JSON(http.StatusNotFound, gin.H{"error": "page not found"})
		return
	}

	var req struct {
		SnapshotName string `json:"snapshotName"`
	}
	if err := ctx.ShouldBindJSON(&req); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if page.Spec.HeadSnapshot == req.SnapshotName {
		ctx.JSON(http.StatusOK, convertPageToHaloFormat(*page))
		return
	}

	snap, err := c.snapshotService.GetSnapshot(ctx.Request.Context(), req.SnapshotName)
	if err != nil {
		ctx.JSON(http.StatusNotFound, gin.H{"error": "snapshot not found"})
		return
	}

	username, _ := ctx.Get("username")
	owner := fmt.Sprintf("%v", username)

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
		RawContent:     snap.Spec.RawContent,
		Content:        snap.Spec.Content,
		RawType:        snap.Spec.RawType,
		Owner:          owner,
		LastModifyTime: &now,
	}

	if err := c.client.Create(ctx.Request.Context(), newSnap); err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": "failed to create snapshot"})
		return
	}

	page.Spec.HeadSnapshot = newSnapName

	if err := c.pageService.UpdatePage(ctx.Request.Context(), page); err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, convertPageToHaloFormat(*page))
}

func (c *PageController) DeletePageContent(ctx *gin.Context) {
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

	if page.Spec.BaseSnapshot == snapshotName {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "the first snapshot cannot be deleted"})
		return
	}

	if page.Spec.ReleaseSnapshot == snapshotName {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "the snapshot to delete is the release snapshot, please revert to another snapshot first"})
		return
	}

	if page.Spec.HeadSnapshot == snapshotName {
		page.Spec.HeadSnapshot = page.Spec.ReleaseSnapshot
		if err := c.pageService.UpdatePage(ctx.Request.Context(), page); err != nil {
			ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
	}

	gvk := resource.GroupVersionKind{
		Group:   content.SnapshotGroup,
		Version: content.SnapshotVersion,
		Kind:    content.SnapshotKind,
	}
	if err := c.client.Delete(ctx.Request.Context(), snapshotName, gvk); err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	baseSnap, err := c.snapshotService.GetSnapshot(ctx.Request.Context(), page.Spec.BaseSnapshot)
	if err != nil {
		ctx.JSON(http.StatusOK, shared.ContentWrapper("", "", "", ""))
		return
	}

	ctx.JSON(http.StatusOK, shared.ContentWrapper(
		baseSnap.Metadata.Name, baseSnap.Spec.RawContent, baseSnap.Spec.Content, baseSnap.Spec.RawType,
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

var defaultPageController *PageController

func ListPages(c *gin.Context) {
	defaultPageController.ListPages(c)
}

func CreatePage(c *gin.Context) {
	defaultPageController.CreatePage(c)
}

func GetPage(c *gin.Context) {
	defaultPageController.GetPage(c)
}

func GetPageSnapshotContent(c *gin.Context) {
	defaultPageController.GetPageSnapshotContent(c)
}

func UpdatePageFull(c *gin.Context) {
	defaultPageController.UpdatePageFull(c)
}

func PatchPage(c *gin.Context) {
	defaultPageController.PatchPage(c)
}

func DeletePage(c *gin.Context) {
	defaultPageController.DeletePage(c)
}

func UpdatePage(c *gin.Context) {
	defaultPageController.UpdatePage(c)
}

func PublishPage(c *gin.Context) {
	defaultPageController.PublishPage(c)
}

func GetPageHeadContent(c *gin.Context) {
	defaultPageController.GetPageHeadContent(c)
}

func GetPageReleaseContent(c *gin.Context) {
	defaultPageController.GetPageReleaseContent(c)
}

func UpdatePageContent(c *gin.Context) {
	defaultPageController.UpdatePageContent(c)
}

func DeletePageContent(c *gin.Context) {
	defaultPageController.DeletePageContent(c)
}

func ListPageSnapshots(c *gin.Context) {
	defaultPageController.ListPageSnapshots(c)
}

func RevertPageContent(c *gin.Context) {
	defaultPageController.RevertPageContent(c)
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

func (c *PageController) generatePageExcerpt(ctx context.Context, page *content.SinglePage) string {
	if page.Spec.ReleaseSnapshot == "" {
		return ""
	}

	snap, err := c.snapshotService.GetSnapshot(ctx, page.Spec.ReleaseSnapshot)
	if err != nil {
		return ""
	}

	contentStr := snap.Spec.Content
	if contentStr == "" {
		return ""
	}

	// Remove HTML tags
	text := stripHTMLTags(contentStr)

	// Trim whitespace
	text = strings.TrimSpace(text)

	// Limit to 150 characters
	if len(text) > 150 {
		text = text[:150] + "..."
	}

	return text
}

func stripHTMLTags(html string) string {
	var result strings.Builder
	inTag := false

	for _, r := range html {
		if r == '<' {
			inTag = true
			continue
		}
		if r == '>' {
			inTag = false
			continue
		}
		if !inTag {
			result.WriteRune(r)
		}
	}

	return result.String()
}
