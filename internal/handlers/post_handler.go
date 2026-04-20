package handlers

import (
	"context"
	"fmt"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"

	"openolah/internal/extension/content"
	"openolah/internal/extension/resource"
)

type PostRequest struct {
	Title       string   `json:"title"`
	Slug        string   `json:"slug"`
	Content     string   `json:"content"`
	Status      string   `json:"status"`
	Categories  []string `json:"categories"`
	Tags        []string `json:"tags"`
	Thumbnail   string   `json:"thumbnail"`
	Excerpt     string   `json:"excerpt"`
	AllowComment bool    `json:"allowComment"`
}

func ListPosts(c *gin.Context) {
	opts := resource.ListOptions{
		Page:     parseIntQuery(c, "page", 1),
		PageSize: parseIntQuery(c, "size", 20),
	}

	posts, err := listPosts(c.Request.Context(), opts)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	items := make([]interface{}, len(posts))
	for i, post := range posts {
		items[i] = convertPostToHaloFormat(post)
	}

	c.JSON(http.StatusOK, gin.H{
		"items": items,
		"total": len(posts),
		"page":  opts.Page,
		"size":  opts.PageSize,
	})
}

func GetPost(c *gin.Context) {
	name := c.Param("id")

	post, err := getPost(c.Request.Context(), name)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "post not found"})
		return
	}

	c.JSON(http.StatusOK, convertPostToHaloFormat(*post))
}

func CreatePost(c *gin.Context) {
	var req PostRequest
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

	spec := content.PostSpec{
		Title:        req.Title,
		Slug:         req.Slug,
		Owner:        fmt.Sprintf("%v", username),
		Deleted:      false,
		Publish:      publish,
		PublishTime:  publishTime,
		AllowComment: req.AllowComment,
		Visible:      content.VisiblePublic,
		Categories:   req.Categories,
		Tags:         req.Tags,
		Excerpt: content.PostExcerpt{
			AutoGenerate: true,
			Raw:          req.Excerpt,
		},
	}

	post := content.NewPost(name)
	post.Spec = spec

	if err := createExtension(c.Request.Context(), post); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to create post"})
		return
	}

	c.JSON(http.StatusCreated, convertPostToHaloFormat(*post))
}

func UpdatePost(c *gin.Context) {
	name := c.Param("id")

	post, err := getPost(c.Request.Context(), name)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "post not found"})
		return
	}

	var req PostRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	post.Spec.Title = req.Title
	post.Spec.Slug = req.Slug
	post.Spec.Categories = req.Categories
	post.Spec.Tags = req.Tags
	post.Spec.AllowComment = req.AllowComment

	if req.Status == "PUBLISHED" && !post.Spec.Publish {
		post.Spec.Publish = true
		now := time.Now()
		post.Spec.PublishTime = &now
	}

	if err := updateExtension(c.Request.Context(), post); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, convertPostToHaloFormat(*post))
}

func DeletePost(c *gin.Context) {
	name := c.Param("id")

	gvk := resource.GroupVersionKind{
		Group:   content.PostGroup,
		Version: content.PostVersion,
		Kind:    content.PostKind,
	}

	if err := deleteExtension(c.Request.Context(), name, gvk); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusNoContent, nil)
}

func PublishPost(c *gin.Context) {
	name := c.Param("id")

	post, err := getPost(c.Request.Context(), name)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "post not found"})
		return
	}

	post.Spec.Publish = true
	now := time.Now()
	post.Spec.PublishTime = &now
	post.SetPublished(true)

	if err := updateExtension(c.Request.Context(), post); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, convertPostToHaloFormat(*post))
}

func UnpublishPost(c *gin.Context) {
	name := c.Param("id")

	post, err := getPost(c.Request.Context(), name)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "post not found"})
		return
	}

	post.Spec.Publish = false
	post.SetPublished(false)

	if err := updateExtension(c.Request.Context(), post); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, convertPostToHaloFormat(*post))
}

func RecyclePost(c *gin.Context) {
	name := c.Param("id")

	post, err := getPost(c.Request.Context(), name)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "post not found"})
		return
	}

	post.Spec.Deleted = true
	post.SetRecycled(true)

	if err := updateExtension(c.Request.Context(), post); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, convertPostToHaloFormat(*post))
}

func PatchPost(c *gin.Context) {
	name := c.Param("id")

	post, err := getPost(c.Request.Context(), name)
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

	if err := updateExtension(c.Request.Context(), post); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, convertPostToHaloFormat(*post))
}

func GetPostHeadContent(c *gin.Context) {
	name := c.Param("id")

	post, err := getPost(c.Request.Context(), name)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "post not found"})
		return
	}

	if post.Spec.HeadSnapshot == "" {
		c.JSON(http.StatusOK, gin.H{"content": ""})
		return
	}

	snap, err := getSnapshot(c.Request.Context(), post.Spec.HeadSnapshot)
	if err != nil {
		c.JSON(http.StatusOK, gin.H{"content": ""})
		return
	}

	c.JSON(http.StatusOK, gin.H{"content": snap.Spec.Content})
}

func getPost(ctx context.Context, name string) (*content.Post, error) {
	post := &content.Post{}
	if err := getExtension(ctx, name, post); err != nil {
		return nil, err
	}
	return post, nil
}

func listPosts(ctx context.Context, opts resource.ListOptions) ([]content.Post, error) {
	gvk := resource.GroupVersionKind{
		Group:   content.PostGroup,
		Version: content.PostVersion,
		Kind:    content.PostKind,
	}
	exts, err := listExtensions(ctx, gvk, opts)
	if err != nil {
		return nil, err
	}
	posts := make([]content.Post, 0, len(exts))
	for _, ext := range exts {
		if post, ok := ext.(*content.Post); ok {
			posts = append(posts, *post)
		}
	}
	return posts, nil
}

func convertPostToHaloFormat(post content.Post) map[string]interface{} {
	status := "DRAFT"
	if post.Spec.Publish {
		status = "PUBLISHED"
	}

	return map[string]interface{}{
		"apiVersion": content.PostGroup + "/" + content.PostVersion,
		"kind":       content.PostKind,
		"metadata": map[string]interface{}{
			"name":              post.Metadata.Name,
			"creationTimestamp": post.Metadata.CreationTimestamp,
			"labels":            post.Metadata.Labels,
		},
		"spec": map[string]interface{}{
			"title":        post.Spec.Title,
			"slug":         post.Spec.Slug,
			"publish":      post.Spec.Publish,
			"publishTime":  post.Spec.PublishTime,
			"categories":   post.Spec.Categories,
			"tags":         post.Spec.Tags,
			"allowComment": post.Spec.AllowComment,
			"excerpt":      post.Spec.Excerpt,
		},
		"status": map[string]interface{}{
			"phase":     status,
			"permalink": post.Status.Permalink,
		},
	}
}
