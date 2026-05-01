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

func ListPosts(c *gin.Context) {
	opts := resource.ListOptions{
		Page:     parseIntQuery(c, "page", 1),
		PageSize: parseIntQuery(c, "size", 20),
		Labels:   parseLabelSelector(c.Query("labelSelector")),
	}

	fieldSelectorRaw := c.QueryArray("fieldSelector")
	fieldSelectors := parsePostFieldSelector(fieldSelectorRaw)

	posts, totalCount, err := listPosts(c.Request.Context(), opts)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	items := make([]interface{}, 0, len(posts))
	for _, post := range posts {
		// filter by fieldSelector
		if !matchPostFieldSelectors(post, fieldSelectors) {
			continue
		}
		item, err := convertToListedPost(c.Request.Context(), post)
		if err != nil {
			items = append(items, convertPostToHaloFormat(post))
			continue
		}
		items = append(items, item)
	}

	// Use in-memory filtered count when fieldSelectors are present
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

	// Check slug uniqueness if slug is being changed
	if req.Post.Spec.Slug != "" && req.Post.Spec.Slug != post.Spec.Slug {
		if exists, err := checkPostSlugExists(c.Request.Context(), req.Post.Spec.Slug, name); err != nil {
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

	if err := updateExtension(c.Request.Context(), post); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, convertPostToHaloFormat(*post))
}

// UpdatePostContentApi handles PUT /apis/content.halo.run/v1alpha1/posts/{name}
// Content API sends a full Post object directly (not wrapped in {post, content})
func UpdatePostContentApi(c *gin.Context) {
	name := c.Param("id")

	post, err := getPost(c.Request.Context(), name)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "post not found"})
		return
	}

	var incoming content.Post
	if err := c.ShouldBindJSON(&incoming); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// Replace user-facing spec fields from the incoming post
	// Preserve internal fields like Owner, HeadSnapshot, BaseSnapshot, ReleaseSnapshot
	post.Spec.Title = incoming.Spec.Title
	post.Spec.Slug = incoming.Spec.Slug
	post.Spec.Categories = incoming.Spec.Categories
	post.Spec.Tags = incoming.Spec.Tags
	post.Spec.AllowComment = incoming.Spec.AllowComment
	post.Spec.Visible = incoming.Spec.Visible
	post.Spec.Cover = incoming.Spec.Cover
	post.Spec.Deleted = incoming.Spec.Deleted
	post.Spec.Pinned = incoming.Spec.Pinned
	post.Spec.Priority = incoming.Spec.Priority
	post.Spec.Template = incoming.Spec.Template
	post.Spec.Excerpt = incoming.Spec.Excerpt

	if incoming.Spec.Publish && !post.Spec.Publish {
		post.Spec.Publish = true
		now := time.Now()
		post.Spec.PublishTime = &now
	}

	// Sync deleted label with Spec.Deleted
	if incoming.Spec.Deleted {
		post.SetRecycled(true)
	} else {
		post.SetRecycled(false)
	}

	// Merge annotations
	if incoming.Metadata != nil && incoming.Metadata.Annotations != nil {
		if post.Metadata.Annotations == nil {
			post.Metadata.Annotations = make(map[string]string)
		}
		for k, v := range incoming.Metadata.Annotations {
			post.Metadata.Annotations[k] = v
		}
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
		c.JSON(http.StatusOK, gin.H{
			"snapshotName": nil,
			"raw":          "",
			"content":      "",
			"rawType":      "HTML",
		})
		return
	}

	snap, err := getSnapshot(c.Request.Context(), post.Spec.HeadSnapshot)
	if err != nil {
		c.JSON(http.StatusOK, gin.H{
			"snapshotName": post.Spec.HeadSnapshot,
			"raw":          "",
			"content":      "",
			"rawType":      "HTML",
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"snapshotName": post.Spec.HeadSnapshot,
		"raw":          snap.Spec.RawContent,
		"content":      snap.Spec.Content,
		"rawType":      snap.Spec.RawType,
	})
}

func getPost(ctx context.Context, name string) (*content.Post, error) {
	post := &content.Post{}
	post.APIVersion = content.PostGroup + "/" + content.PostVersion
	post.Kind = content.PostKind
	if err := getExtension(ctx, name, post); err != nil {
		return nil, err
	}

	// Ensure deleted label exists
	labels := post.Metadata.GetLabels()
	if _, exists := labels[content.PostLabelDeleted]; !exists {
		if post.Spec.Deleted {
			labels[content.PostLabelDeleted] = "true"
		} else {
			labels[content.PostLabelDeleted] = "false"
		}
		if err := updateExtension(ctx, post); err != nil {
			return nil, fmt.Errorf("failed to update post labels: %w", err)
		}
	}

	// Auto-create empty snapshot for posts without content
	if post.Spec.HeadSnapshot == "" {
		snapshotName := uuid.New().String()
		snapshot := content.NewSnapshot(snapshotName)
		snapshot.Spec.SubjectRef = content.Ref{
			Group:   content.PostGroup,
			Version: content.PostVersion,
			Kind:    content.PostKind,
			Name:    name,
		}
		snapshot.Spec.RawType = "HTML"

		if err := createExtension(ctx, snapshot); err != nil {
			return nil, fmt.Errorf("failed to create empty snapshot: %w", err)
		}

		post.Spec.HeadSnapshot = snapshotName
		post.Spec.BaseSnapshot = snapshotName
		if err := updateExtension(ctx, post); err != nil {
			return nil, fmt.Errorf("failed to update post with snapshot: %w", err)
		}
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
			"title":           post.Spec.Title,
			"slug":            post.Spec.Slug,
			"publish":         post.Spec.Publish,
			"publishTime":     post.Spec.PublishTime,
			"headSnapshot":    post.Spec.HeadSnapshot,
			"baseSnapshot":    post.Spec.BaseSnapshot,
			"releaseSnapshot": post.Spec.ReleaseSnapshot,
			"categories":      post.Spec.Categories,
			"tags":            post.Spec.Tags,
			"allowComment":    post.Spec.AllowComment,
			"excerpt":         post.Spec.Excerpt,
			"cover":           post.Spec.Cover,
			"deleted":         post.Spec.Deleted,
			"visible":         post.Spec.Visible,
		},
		"status": map[string]interface{}{
			"phase":     status,
			"permalink": post.Status.Permalink,
		},
	}
}

func GetPostReleaseContent(c *gin.Context) {
	name := c.Param("id")

	post, err := getPost(c.Request.Context(), name)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "post not found"})
		return
	}

	if post.Spec.ReleaseSnapshot == "" {
		c.JSON(http.StatusOK, contentWrapper("", "", "", ""))
		return
	}

	snap, err := getSnapshot(c.Request.Context(), post.Spec.ReleaseSnapshot)
	if err != nil {
		c.JSON(http.StatusOK, contentWrapper("", "", "", ""))
		return
	}

	c.JSON(http.StatusOK, contentWrapper(
		snap.Metadata.Name, snap.Spec.RawContent, snap.Spec.Content, snap.Spec.RawType,
	))
}

func UpdatePostContent(c *gin.Context) {
	name := c.Param("id")

	post, err := getPost(c.Request.Context(), name)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "post not found"})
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
			Group:   content.PostGroup,
			Version: content.PostVersion,
			Kind:    content.PostKind,
			Name:    name,
		},
		RawContent:     req.Raw,
		Content:        req.Content,
		RawType:        req.RawType,
		Owner:          owner,
		LastModifyTime: &now,
	}

	if err := createExtension(c.Request.Context(), snap); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to create snapshot"})
		return
	}

	post.Spec.HeadSnapshot = snapName

	if err := updateExtension(c.Request.Context(), post); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, convertPostToHaloFormat(*post))
}

func ListPostSnapshots(c *gin.Context) {
	name := c.Param("id")

	post, err := getPost(c.Request.Context(), name)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "post not found"})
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

	// Filter snapshots that belong to this post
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
				"subjectRef": map[string]interface{}{
					"group":   snap.Spec.SubjectRef.Group,
					"version": snap.Spec.SubjectRef.Version,
					"kind":    snap.Spec.SubjectRef.Kind,
					"name":    snap.Spec.SubjectRef.Name,
				},
				"rawType": snap.Spec.RawType,
				"owner":   snap.Spec.Owner,
			},
		})
	}

	_ = post

	c.JSON(http.StatusOK, items)
}

// fieldSelectorItem represents a parsed field selector like "spec.slug=about" or "metadata.name!=foo"
type postFieldSelectorItem struct {
	Field    string
	Value    string
	NotEqual bool
}

func parsePostFieldSelector(raw []string) []postFieldSelectorItem {
	var result []postFieldSelectorItem
	for _, r := range raw {
		if r == "" {
			continue
		}
		notEqual := false
		val := r
		if strings.Contains(r, "!=") {
			notEqual = true
			parts := strings.SplitN(r, "!=", 2)
			result = append(result, postFieldSelectorItem{
				Field:    parts[0],
				Value:    parts[1],
				NotEqual: notEqual,
			})
			continue
		}
		parts := strings.SplitN(val, "=", 2)
		if len(parts) == 2 {
			result = append(result, postFieldSelectorItem{
				Field: parts[0],
				Value: parts[1],
			})
		}
	}
	return result
}

func matchPostFieldSelectors(post content.Post, selectors []postFieldSelectorItem) bool {
	for _, sel := range selectors {
		var actualValue string
		switch sel.Field {
		case "spec.slug":
			actualValue = post.Spec.Slug
		case "metadata.name":
			actualValue = post.Metadata.Name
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

// checkPostSlugExists checks if a slug is already used by another post
func checkPostSlugExists(ctx context.Context, slug string, excludeName string) (bool, error) {
	opts := resource.ListOptions{
		Page:     1,
		PageSize: 1000,
	}

	posts, _, err := listPosts(ctx, opts)
	if err != nil {
		return false, err
	}

	for _, post := range posts {
		if post.Metadata.Name != excludeName && post.Spec.Slug == slug {
			return true, nil
		}
	}
	return false, nil
}
