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
	Name        string            `json:"name"`
	Annotations map[string]string `json:"annotations,omitempty"`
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

func ListPosts(c *gin.Context) {
	opts := resource.ListOptions{
		Page:     parseIntQuery(c, "page", 1),
		PageSize: parseIntQuery(c, "size", 20),
	}

	posts, totalCount, err := listPosts(c.Request.Context(), opts)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	items := make([]interface{}, len(posts))
	for i, post := range posts {
		item, err := convertToListedPost(c.Request.Context(), post)
		if err != nil {
			items[i] = convertPostToHaloFormat(post)
			continue
		}
		items[i] = item
	}

	page := opts.Page
	size := opts.PageSize
	hasNext := int64(page*size) < totalCount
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
	name := req.Post.Metadata.Name
	if name == "" {
		name = uuid.New().String()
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

	if err := createExtension(c.Request.Context(), post); err != nil {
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

		if err := createExtension(c.Request.Context(), snapshot); err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to create snapshot"})
			return
		}

		post.Spec.HeadSnapshot = snapshotName
		post.Spec.BaseSnapshot = snapshotName
		if err := updateExtension(c.Request.Context(), post); err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to update post snapshot"})
			return
		}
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
	post.APIVersion = content.PostGroup + "/" + content.PostVersion
	post.Kind = content.PostKind
	if err := getExtension(ctx, name, post); err != nil {
		return nil, err
	}
	return post, nil
}

func listPosts(ctx context.Context, opts resource.ListOptions) ([]content.Post, int64, error) {
	gvk := resource.GroupVersionKind{
		Group:   content.PostGroup,
		Version: content.PostVersion,
		Kind:    content.PostKind,
	}

	total, err := extClient.Count(ctx, gvk, opts)
	if err != nil {
		return nil, 0, err
	}

	exts, err := listExtensions(ctx, gvk, opts)
	if err != nil {
		return nil, 0, err
	}
	posts := make([]content.Post, 0, len(exts))
	for _, ext := range exts {
		if post, ok := ext.(*content.Post); ok {
			posts = append(posts, *post)
		}
	}
	return posts, total, nil
}

func convertToListedPost(ctx context.Context, post content.Post) (map[string]interface{}, error) {
	postMap := convertPostToHaloFormat(post)

	// resolve categories
	categories := make([]map[string]interface{}, 0)
	for _, catName := range post.Spec.Categories {
		cat, err := getCategory(ctx, catName)
		if err != nil {
			continue
		}
		categories = append(categories, map[string]interface{}{
			"apiVersion": content.CategoryGroup + "/" + content.CategoryVersion,
			"kind":       content.CategoryKind,
			"metadata": map[string]interface{}{
				"name":              cat.Metadata.Name,
				"creationTimestamp": cat.Metadata.CreationTimestamp,
			},
			"spec": map[string]interface{}{
				"displayName":  cat.Spec.DisplayName,
				"slug":         cat.Spec.Slug,
				"description":  cat.Spec.Description,
				"cover":        cat.Spec.Cover,
				"template":     cat.Spec.Template,
				"priority":     cat.Spec.Priority,
				"parentName":   cat.Spec.ParentName,
				"hideFromList": cat.Spec.HideFromList,
				"children":     cat.Spec.Children,
			},
			"status": map[string]interface{}{
				"permalink": cat.Status.Permalink,
			},
		})
	}

	// resolve tags
	tags := make([]map[string]interface{}, 0)
	for _, tagName := range post.Spec.Tags {
		tag, err := getTag(ctx, tagName)
		if err != nil {
			continue
		}
		tags = append(tags, map[string]interface{}{
			"apiVersion": content.TagGroup + "/" + content.TagVersion,
			"kind":       content.TagKind,
			"metadata": map[string]interface{}{
				"name":              tag.Metadata.Name,
				"creationTimestamp": tag.Metadata.CreationTimestamp,
			},
			"spec": map[string]interface{}{
				"displayName": tag.Spec.DisplayName,
				"slug":        tag.Spec.Slug,
				"color":       tag.Spec.Color,
				"cover":       tag.Spec.Cover,
			},
			"status": map[string]interface{}{
				"permalink": tag.Status.Permalink,
			},
		})
	}

	// resolve owner / contributors
	ownerName := post.GetOwner()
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
		"post":         postMap,
		"categories":   categories,
		"tags":         tags,
		"contributors": contributors,
		"owner":        owner,
		"stats": map[string]interface{}{
			"upvote":          0,
			"downvote":        0,
			"visit":           0,
			"comment":         0,
			"approvedComment": 0,
		},
	}

	return result, nil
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
