package console

import (
	"fmt"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"

	"openolah/internal/extension/content"
	"openolah/internal/extension/resource"
	"openolah/internal/handler/shared"
	"openolah/internal/service"
)

type PostHandler struct {
	postService service.PostService
}

func NewPostHandler(postService service.PostService) *PostHandler {
	return &PostHandler{postService: postService}
}

type PostRequest struct {
	Post    PostRequestPost    `json:"post"`
	Content PostRequestContent `json:"content"`
}

type PostRequestPost struct {
	APIVersion string          `json:"apiVersion"`
	Kind       string          `json:"kind"`
	Metadata   PostRequestMeta `json:"metadata"`
	Spec       PostRequestSpec `json:"spec"`
}

type PostRequestMeta struct {
	Name         string            `json:"name"`
	GenerateName string            `json:"generateName,omitempty"`
	Annotations  map[string]string `json:"annotations,omitempty"`
}

type PostRequestSpec struct {
	Title        string             `json:"title"`
	Slug         string             `json:"slug"`
	Template     string             `json:"template"`
	Cover        string             `json:"cover"`
	Deleted      bool               `json:"deleted"`
	Publish      bool               `json:"publish"`
	Pinned       bool               `json:"pinned"`
	AllowComment bool               `json:"allowComment"`
	Visible      string             `json:"visible"`
	Priority     int                `json:"priority"`
	Excerpt      PostRequestExcerpt `json:"excerpt"`
	Categories   []string           `json:"categories"`
	Tags         []string           `json:"tags"`
	HtmlMetas    []interface{}      `json:"htmlMetas"`
}

type PostRequestExcerpt struct {
	AutoGenerate bool   `json:"autoGenerate"`
	Raw          string `json:"raw"`
}

type PostRequestContent struct {
	Raw     string `json:"raw"`
	Content string `json:"content"`
	RawType string `json:"rawType"`
}

func (h *PostHandler) ListPosts(c *gin.Context) {
	opts := resource.ListOptions{
		Page:     shared.ParseIntQuery(c, "page", 1),
		PageSize: shared.ParseIntQuery(c, "size", 20),
		Labels:   shared.ParseLabelSelector(c.Query("labelSelector")),
	}

	fieldSelectorRaw := c.QueryArray("fieldSelector")
	fieldSelectors := service.ParsePostFieldSelector(fieldSelectorRaw)

	posts, totalCount, err := h.postService.ListPosts(c.Request.Context(), opts)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	items := make([]interface{}, 0, len(posts))
	for _, post := range posts {
		if !service.MatchPostFieldSelectors(post, fieldSelectors) {
			continue
		}
		item, err := h.postService.ConvertToListedPost(c.Request.Context(), post)
		if err != nil {
			items = append(items, h.postService.ConvertToHaloFormat(post))
			continue
		}
		items = append(items, item)
	}

	filteredTotal := int64(len(items))
	if len(fieldSelectors) > 0 {
		totalCount = filteredTotal
	}

	page := opts.Page
	size := opts.PageSize
	hasNext := page*size < int(totalCount)
	hasPrevious := page > 1

	c.JSON(http.StatusOK, gin.H{
		"items":       items,
		"total":       totalCount,
		"page":        page,
		"size":        size,
		"hasNext":     hasNext,
		"hasPrevious": hasPrevious,
		"hasNextPage": hasNext,
		"hasPrevPage": hasPrevious,
	})
}

func (h *PostHandler) GetPost(c *gin.Context) {
	name := c.Param("id")

	post, err := h.postService.GetPostWithSnapshot(c.Request.Context(), name)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "post not found"})
		return
	}

	c.JSON(http.StatusOK, h.postService.ConvertToHaloFormat(*post))
}

func (h *PostHandler) CreatePost(c *gin.Context) {
	var req PostRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	username, _ := c.Get("username")
	name := req.Post.Metadata.Name
	if name == "" {
		if req.Post.Metadata.GenerateName != "" {
			name = req.Post.Metadata.GenerateName + uuid.New().String()
		} else {
			name = uuid.New().String()
		}
	}

	publish := req.Post.Spec.Publish
	var publishTime *time.Time
	if publish {
		now := time.Now()
		publishTime = &now
	}

	visible := content.VisiblePublic
	if req.Post.Spec.Visible != "" {
		visible = content.VisibleEnum(req.Post.Spec.Visible)
	}

	spec := content.PostSpec{
		Title:        req.Post.Spec.Title,
		Slug:         req.Post.Spec.Slug,
		Owner:        fmt.Sprintf("%v", username),
		Deleted:      req.Post.Spec.Deleted,
		Publish:      publish,
		PublishTime:  publishTime,
		AllowComment: req.Post.Spec.AllowComment,
		Visible:      visible,
		Pinned:       req.Post.Spec.Pinned,
		Priority:     req.Post.Spec.Priority,
		Categories:   req.Post.Spec.Categories,
		Tags:         req.Post.Spec.Tags,
		Excerpt: content.PostExcerpt{
			AutoGenerate: req.Post.Spec.Excerpt.AutoGenerate,
			Raw:          req.Post.Spec.Excerpt.Raw,
		},
	}

	post := content.NewPost(name)
	post.Spec = spec
	post.Metadata.Annotations = req.Post.Metadata.Annotations
	post.Metadata.GetLabels()[content.PostLabelDeleted] = "false"

	if err := h.postService.CreatePost(c.Request.Context(), post); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to create post"})
		return
	}

	if req.Content.Raw != "" || req.Content.Content != "" {
		snapshotName := uuid.New().String()
		snapshot := content.NewSnapshot(snapshotName)
		snapshot.Spec.SubjectRef = content.Ref{
			Group:   content.PostGroup,
			Version: content.PostVersion,
			Kind:    content.PostKind,
			Name:    name,
		}
		snapshot.Spec.RawContent = req.Content.Raw
		snapshot.Spec.Content = req.Content.Content
		snapshot.Spec.RawType = req.Content.RawType

		if err := shared.CreateExtension(c.Request.Context(), snapshot); err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to create snapshot"})
			return
		}

		post.Spec.HeadSnapshot = snapshotName
		post.Spec.BaseSnapshot = snapshotName
		if err := h.postService.UpdatePost(c.Request.Context(), post); err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to update post snapshot"})
			return
		}
	}

	c.JSON(http.StatusCreated, h.postService.ConvertToHaloFormat(*post))
}

func (h *PostHandler) UpdatePost(c *gin.Context) {
	name := c.Param("id")

	post, err := h.postService.GetPostWithSnapshot(c.Request.Context(), name)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "post not found"})
		return
	}

	var req PostRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if req.Post.Spec.Slug != "" && req.Post.Spec.Slug != post.Spec.Slug {
		if exists, err := h.postService.CheckSlugExists(c.Request.Context(), req.Post.Spec.Slug, name); err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		} else if exists {
			c.JSON(http.StatusConflict, gin.H{"error": "别名已存在"})
			return
		}
	}

	post.Spec.Title = req.Post.Spec.Title
	post.Spec.Slug = req.Post.Spec.Slug
	post.Spec.Categories = req.Post.Spec.Categories
	post.Spec.Tags = req.Post.Spec.Tags
	post.Spec.AllowComment = req.Post.Spec.AllowComment

	if req.Post.Spec.Publish && !post.Spec.Publish {
		post.Spec.Publish = true
		now := time.Now()
		post.Spec.PublishTime = &now
	}

	if err := h.postService.UpdatePost(c.Request.Context(), post); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, h.postService.ConvertToHaloFormat(*post))
}

func (h *PostHandler) DeletePost(c *gin.Context) {
	name := c.Param("id")

	if err := h.postService.DeletePost(c.Request.Context(), name); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusNoContent, nil)
}

func (h *PostHandler) PublishPost(c *gin.Context) {
	name := c.Param("id")

	post, err := h.postService.PublishPost(c.Request.Context(), name)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "post not found"})
		return
	}

	c.JSON(http.StatusOK, h.postService.ConvertToHaloFormat(*post))
}

func (h *PostHandler) UnpublishPost(c *gin.Context) {
	name := c.Param("id")

	post, err := h.postService.UnpublishPost(c.Request.Context(), name)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "post not found"})
		return
	}

	c.JSON(http.StatusOK, h.postService.ConvertToHaloFormat(*post))
}

func (h *PostHandler) RecyclePost(c *gin.Context) {
	name := c.Param("id")

	post, err := h.postService.RecyclePost(c.Request.Context(), name)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "post not found"})
		return
	}

	c.JSON(http.StatusOK, h.postService.ConvertToHaloFormat(*post))
}

func (h *PostHandler) PatchPost(c *gin.Context) {
	name := c.Param("id")

	post, err := h.postService.GetPostWithSnapshot(c.Request.Context(), name)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "post not found"})
		return
	}

	var patch map[string]interface{}
	if err := c.ShouldBindJSON(&patch); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if spec, ok := patch["spec"].(map[string]interface{}); ok {
		if title, ok := spec["title"].(string); ok {
			post.Spec.Title = title
		}
		if slug, ok := spec["slug"].(string); ok {
			post.Spec.Slug = slug
		}
		if categories, ok := spec["categories"].([]interface{}); ok {
			post.Spec.Categories = make([]string, 0)
			for _, cat := range categories {
				if s, ok := cat.(string); ok {
					post.Spec.Categories = append(post.Spec.Categories, s)
				}
			}
		}
		if tags, ok := spec["tags"].([]interface{}); ok {
			post.Spec.Tags = make([]string, 0)
			for _, tag := range tags {
				if s, ok := tag.(string); ok {
					post.Spec.Tags = append(post.Spec.Tags, s)
				}
			}
		}
	}

	if err := h.postService.UpdatePost(c.Request.Context(), post); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, h.postService.ConvertToHaloFormat(*post))
}

func (h *PostHandler) GetPostHeadContent(c *gin.Context) {
	name := c.Param("id")

	result, err := h.postService.GetHeadContent(c.Request.Context(), name)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "post not found"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"snapshotName": result.SnapshotName,
		"raw":          result.Raw,
		"content":      result.Content,
		"rawType":      result.RawType,
	})
}

func (h *PostHandler) GetPostReleaseContent(c *gin.Context) {
	name := c.Param("id")

	result, err := h.postService.GetReleaseContent(c.Request.Context(), name)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "post not found"})
		return
	}

	c.JSON(http.StatusOK, shared.ContentWrapper(result.SnapshotName, result.Raw, result.Content, result.RawType))
}

func (h *PostHandler) UpdatePostContent(c *gin.Context) {
	name := c.Param("id")

	var req shared.ContentUpdateParam
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	username, _ := c.Get("username")
	owner := fmt.Sprintf("%v", username)

	post, err := h.postService.UpdateContent(c.Request.Context(), name, req.Raw, req.Content, req.RawType, owner)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, h.postService.ConvertToHaloFormat(*post))
}

func (h *PostHandler) ListPostSnapshots(c *gin.Context) {
	name := c.Param("id")

	opts := resource.ListOptions{
		Page:     shared.ParseIntQuery(c, "page", 1),
		PageSize: shared.ParseIntQuery(c, "size", 100),
	}

	items, err := h.postService.ListSnapshots(c.Request.Context(), name, opts)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	result := make([]interface{}, 0, len(items))
	for _, item := range items {
		result = append(result, map[string]interface{}{
			"metadata": map[string]interface{}{
				"name":              item.Name,
				"creationTimestamp": item.CreationTimestamp,
				"labels":            item.Labels,
				"annotations":       item.Annotations,
			},
			"spec": map[string]interface{}{
				"subjectRef": map[string]interface{}{
					"group":   item.SubjectRef.Group,
					"version": item.SubjectRef.Version,
					"kind":    item.SubjectRef.Kind,
					"name":    item.SubjectRef.Name,
				},
				"rawType": item.RawType,
				"owner":   item.Owner,
			},
		})
	}

	c.JSON(http.StatusOK, result)
}
