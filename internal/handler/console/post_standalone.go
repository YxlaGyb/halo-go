package console

import (
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"

	"openolah/internal/extension/content"
	"openolah/internal/extension/resource"
	"openolah/internal/handler/shared"
)

func ListPosts(c *gin.Context) {
	opts := resource.ListOptions{
		Page:     shared.ParseIntQuery(c, "page", 1),
		PageSize: shared.ParseIntQuery(c, "size", 10),
		Labels:   shared.ParseLabelSelector(c.Query("labelSelector")),
	}

	gvk := resource.GroupVersionKind{
		Group:   content.PostGroup,
		Version: content.PostVersion,
		Kind:    content.PostKind,
	}

	exts, err := shared.ListExtensions(c.Request.Context(), gvk, opts)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	items := make([]interface{}, 0, len(exts))
	for _, ext := range exts {
		if post, ok := ext.(*content.Post); ok {
			items = append(items, convertToListedPost(*post))
		}
	}

	c.JSON(http.StatusOK, gin.H{
		"items": items,
		"total": len(items),
	})
}

func convertToListedPost(post content.Post) map[string]interface{} {
	return map[string]interface{}{
		"post": map[string]interface{}{
			"apiVersion": content.PostGroup + "/" + content.PostVersion,
			"kind":       content.PostKind,
			"metadata": map[string]interface{}{
				"name":              post.Metadata.Name,
				"creationTimestamp": post.Metadata.CreationTimestamp,
				"labels":            post.Metadata.Labels,
			},
			"spec": map[string]interface{}{
				"title":       post.Spec.Title,
				"slug":        post.Spec.Slug,
				"publish":     post.Spec.Publish,
				"publishTime": post.Spec.PublishTime,
				"pinned":      post.Spec.Pinned,
				"categories":  post.Spec.Categories,
				"tags":        post.Spec.Tags,
				"excerpt":     post.Spec.Excerpt,
			},
		},
		"categories":    []interface{}{},
		"tags":          []interface{}{},
		"contributors":  []interface{}{},
		"owner":         nil,
		"stats":         map[string]interface{}{"visit": 0, "upvote": 0, "comment": 0},
	}
}

func CreatePost(c *gin.Context) {
	var req struct {
		APIVersion string `json:"apiVersion"`
		Kind       string `json:"kind"`
		Metadata   struct {
			Name         string `json:"name"`
			GenerateName string `json:"generateName"`
		} `json:"metadata"`
		Spec content.PostSpec `json:"spec"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	name := req.Metadata.Name
	if name == "" {
		if req.Metadata.GenerateName != "" {
			name = req.Metadata.GenerateName + uuid.New().String()
		} else {
			name = uuid.New().String()
		}
	}

	post := content.NewPost(name)
	post.Spec = req.Spec
	post.Metadata.CreationTimestamp = time.Now()

	if err := shared.CreateExtension(c.Request.Context(), post); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, convertPostToHaloFormat(*post))
}

func GetPost(c *gin.Context) {
	id := c.Param("id")

	post := content.NewPost("")
	if err := shared.GetExtension(c.Request.Context(), id, post); err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "post not found"})
		return
	}

	c.JSON(http.StatusOK, convertPostToHaloFormat(*post))
}

func UpdatePostContentApi(c *gin.Context) {
	id := c.Param("id")

	post := content.NewPost("")
	if err := shared.GetExtension(c.Request.Context(), id, post); err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "post not found"})
		return
	}

	var req struct {
		Spec content.PostSpec `json:"spec"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	post.Spec = req.Spec

	if err := shared.UpdateExtension(c.Request.Context(), post); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, convertPostToHaloFormat(*post))
}

func PatchPost(c *gin.Context) {
	id := c.Param("id")

	post := content.NewPost("")
	if err := shared.GetExtension(c.Request.Context(), id, post); err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "post not found"})
		return
	}

	var req map[string]interface{}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if spec, ok := req["spec"].(map[string]interface{}); ok {
		if title, ok := spec["title"].(string); ok {
			post.Spec.Title = title
		}
		if publish, ok := spec["publish"].(bool); ok {
			post.Spec.Publish = publish
		}
	}

	if err := shared.UpdateExtension(c.Request.Context(), post); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, convertPostToHaloFormat(*post))
}

func DeletePost(c *gin.Context) {
	id := c.Param("id")

	gvk := resource.GroupVersionKind{
		Group:   content.PostGroup,
		Version: content.PostVersion,
		Kind:    content.PostKind,
	}

	if err := shared.DeleteExtension(c.Request.Context(), id, gvk); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "deleted"})
}

func PublishPost(c *gin.Context) {
	id := c.Param("id")

	post := content.NewPost("")
	if err := shared.GetExtension(c.Request.Context(), id, post); err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "post not found"})
		return
	}

	post.Spec.Publish = true
	now := time.Now()
	post.Spec.PublishTime = &now

	if err := shared.UpdateExtension(c.Request.Context(), post); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, convertPostToHaloFormat(*post))
}

func UnpublishPost(c *gin.Context) {
	id := c.Param("id")

	post := content.NewPost("")
	if err := shared.GetExtension(c.Request.Context(), id, post); err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "post not found"})
		return
	}

	post.Spec.Publish = false

	if err := shared.UpdateExtension(c.Request.Context(), post); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, convertPostToHaloFormat(*post))
}

func GetPostHeadContent(c *gin.Context) {
	id := c.Param("id")

	post := content.NewPost("")
	if err := shared.GetExtension(c.Request.Context(), id, post); err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "post not found"})
		return
	}

	if post.Spec.HeadSnapshot != "" {
		snap, err := shared.GetSnapshot(c.Request.Context(), post.Spec.HeadSnapshot)
		if err == nil {
			c.JSON(http.StatusOK, gin.H{
				"content": snap.Spec.Content,
			})
			return
		}
	}

	c.JSON(http.StatusOK, gin.H{"content": ""})
}

func convertPostToHaloFormat(post content.Post) map[string]interface{} {
	return map[string]interface{}{
		"apiVersion": content.PostGroup + "/" + content.PostVersion,
		"kind":       content.PostKind,
		"metadata": map[string]interface{}{
			"name":              post.Metadata.Name,
			"creationTimestamp": post.Metadata.CreationTimestamp,
			"labels":            post.Metadata.Labels,
		},
		"spec": map[string]interface{}{
			"title":       post.Spec.Title,
			"slug":        post.Spec.Slug,
			"publish":     post.Spec.Publish,
			"publishTime": post.Spec.PublishTime,
			"pinned":      post.Spec.Pinned,
			"categories":  post.Spec.Categories,
			"tags":        post.Spec.Tags,
			"excerpt":     post.Spec.Excerpt,
		},
	}
}

func UpdatePost(c *gin.Context) {
	UpdatePostContentApi(c)
}

func RecyclePost(c *gin.Context) {
	id := c.Param("id")

	post := content.NewPost("")
	if err := shared.GetExtension(c.Request.Context(), id, post); err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "post not found"})
		return
	}

	post.Spec.Deleted = true

	if err := shared.UpdateExtension(c.Request.Context(), post); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, convertPostToHaloFormat(*post))
}

func GetPostReleaseContent(c *gin.Context) {
	id := c.Param("id")

	post := content.NewPost("")
	if err := shared.GetExtension(c.Request.Context(), id, post); err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "post not found"})
		return
	}

	if post.Spec.ReleaseSnapshot != "" {
		snap, err := shared.GetSnapshot(c.Request.Context(), post.Spec.ReleaseSnapshot)
		if err == nil {
			c.JSON(http.StatusOK, gin.H{
				"content": snap.Spec.Content,
			})
			return
		}
	}

	c.JSON(http.StatusOK, gin.H{"content": ""})
}

func UpdatePostContent(c *gin.Context) {
	id := c.Param("id")

	post := content.NewPost("")
	if err := shared.GetExtension(c.Request.Context(), id, post); err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "post not found"})
		return
	}

	var req struct {
		Content string `json:"content"`
		Raw     string `json:"raw"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	snapName := uuid.New().String()
	snap := content.NewSnapshot(snapName)
	snap.Spec.Content = req.Content
	snap.Spec.RawContent = req.Raw

	if err := shared.CreateExtension(c.Request.Context(), snap); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	post.Spec.HeadSnapshot = snapName

	if err := shared.UpdateExtension(c.Request.Context(), post); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, convertPostToHaloFormat(*post))
}

func ListPostSnapshots(c *gin.Context) {
	id := c.Param("id")

	post := content.NewPost("")
	if err := shared.GetExtension(c.Request.Context(), id, post); err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "post not found"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"items": []interface{}{},
		"total": 0,
	})
}
