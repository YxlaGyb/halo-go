package console

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"

	"openolah/internal/extension/content"
	"openolah/internal/extension/resource"
	"openolah/internal/handler/shared"
	"openolah/internal/service"
)

func ListMyPosts(c *gin.Context) {
	username, exists := c.Get("username")
	if !exists {
		c.JSON(http.StatusForbidden, gin.H{"error": "Unauthorized"})
		return
	}

	opts := resource.ListOptions{
		Page:     shared.ParseIntQuery(c, "page", 1),
		PageSize: shared.ParseIntQuery(c, "size", 20),
		Labels:   shared.ParseLabelSelector(c.Query("labelSelector")),
	}

	postService := service.NewPostService(ExtClient, SearchEngine)
	posts, _, err := postService.ListPosts(c.Request.Context(), opts)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	userMap := getUserMap(c)

	items := make([]interface{}, 0)
	for _, post := range posts {
		if post.GetOwner() != username.(string) {
			continue
		}
		items = append(items, convertToListedPost(post, userMap))
	}

	filteredTotal := int64(len(items))
	page := opts.Page
	size := opts.PageSize
	hasNext := page*size < int(filteredTotal)
	hasPrevious := page > 1

	c.JSON(http.StatusOK, gin.H{
		"first":        page == 1,
		"hasNext":      hasNext,
		"hasPrevious":  hasPrevious,
		"items":        items,
		"last":         !hasNext,
		"page":         page,
		"size":         size,
		"total":        filteredTotal,
		"totalPages":   (int(filteredTotal) + size - 1) / size,
	})
}

func CreateMyPost(c *gin.Context) {
	username, exists := c.Get("username")
	if !exists {
		c.JSON(http.StatusForbidden, gin.H{"error": "Unauthorized"})
		return
	}

	var req PostRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	postService := service.NewPostService(ExtClient, SearchEngine)
	name := req.Post.Metadata.Name
	if name == "" {
		name = "post-" + uuid.New().String()[:8]
	}

	post := content.NewPost(name)
	post.Spec.Title = req.Post.Spec.Title
	post.Spec.Slug = req.Post.Spec.Slug
	post.Spec.Owner = username.(string)
	post.Spec.Categories = req.Post.Spec.Categories
	post.Spec.Tags = req.Post.Spec.Tags
	post.Spec.AllowComment = req.Post.Spec.AllowComment
	post.Metadata.GetLabels()[content.PostLabelDeleted] = "false"

	if err := postService.CreatePost(c.Request.Context(), post); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to create post"})
		return
	}

	c.JSON(http.StatusOK, postService.ConvertToHaloFormat(*post))
}

func GetMyPost(c *gin.Context) {
	name := c.Param("name")
	username, exists := c.Get("username")
	if !exists {
		c.JSON(http.StatusForbidden, gin.H{"error": "Unauthorized"})
		return
	}

	postService := service.NewPostService(ExtClient, SearchEngine)
	post, err := postService.GetPost(c.Request.Context(), name)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "post not found"})
		return
	}

	if post.GetOwner() != username.(string) {
		c.JSON(http.StatusNotFound, gin.H{"error": "post not found"})
		return
	}

	c.JSON(http.StatusOK, postService.ConvertToHaloFormat(*post))
}

func UpdateMyPost(c *gin.Context) {
	name := c.Param("name")
	username, exists := c.Get("username")
	if !exists {
		c.JSON(http.StatusForbidden, gin.H{"error": "Unauthorized"})
		return
	}

	postService := service.NewPostService(ExtClient, SearchEngine)
	post, err := postService.GetPost(c.Request.Context(), name)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "post not found"})
		return
	}

	if post.GetOwner() != username.(string) {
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

	if err := postService.UpdatePost(c.Request.Context(), post); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, postService.ConvertToHaloFormat(*post))
}

func GetMyPostDraft(c *gin.Context) {
	name := c.Param("name")
	username, exists := c.Get("username")
	if !exists {
		c.JSON(http.StatusForbidden, gin.H{"error": "Unauthorized"})
		return
	}

	postService := service.NewPostService(ExtClient, SearchEngine)
	post, err := postService.GetPost(c.Request.Context(), name)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "post not found"})
		return
	}

	if post.GetOwner() != username.(string) {
		c.JSON(http.StatusNotFound, gin.H{"error": "post not found"})
		return
	}

	result, err := postService.GetHeadContent(c.Request.Context(), name)
	if err != nil {
		c.JSON(http.StatusOK, gin.H{
			"apiVersion": content.SnapshotGroup + "/" + content.SnapshotVersion,
			"kind":       content.SnapshotKind,
			"metadata":   gin.H{},
			"spec":       gin.H{},
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"apiVersion": content.SnapshotGroup + "/" + content.SnapshotVersion,
		"kind":       content.SnapshotKind,
		"metadata": gin.H{
			"name": result.SnapshotName,
			"annotations": gin.H{
				"content.halo.run/patched-content": result.Content,
				"content.halo.run/patched-raw":     result.Raw,
			},
		},
		"spec": gin.H{
			"rawType": result.RawType,
		},
	})
}

func UpdateMyPostDraft(c *gin.Context) {
	name := c.Param("name")
	username, exists := c.Get("username")
	if !exists {
		c.JSON(http.StatusForbidden, gin.H{"error": "Unauthorized"})
		return
	}

	postService := service.NewPostService(ExtClient, SearchEngine)
	post, err := postService.GetPost(c.Request.Context(), name)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "post not found"})
		return
	}

	if post.GetOwner() != username.(string) {
		c.JSON(http.StatusNotFound, gin.H{"error": "post not found"})
		return
	}

	var req shared.ContentUpdateParam
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	_, err = postService.UpdateContent(c.Request.Context(), name, req.Raw, req.Content, req.RawType, username.(string))
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"apiVersion": content.SnapshotGroup + "/" + content.SnapshotVersion,
		"kind":       content.SnapshotKind,
		"metadata":   gin.H{},
		"spec": gin.H{
			"rawContent": req.Raw,
			"content":    req.Content,
			"rawType":    req.RawType,
		},
	})
}

func PublishMyPost(c *gin.Context) {
	name := c.Param("name")
	username, exists := c.Get("username")
	if !exists {
		c.JSON(http.StatusForbidden, gin.H{"error": "Unauthorized"})
		return
	}

	postService := service.NewPostService(ExtClient, SearchEngine)
	post, err := postService.GetPost(c.Request.Context(), name)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "post not found"})
		return
	}

	if post.GetOwner() != username.(string) {
		c.JSON(http.StatusNotFound, gin.H{"error": "post not found"})
		return
	}

	post, err = postService.PublishPost(c.Request.Context(), name)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, postService.ConvertToHaloFormat(*post))
}

func UnpublishMyPost(c *gin.Context) {
	name := c.Param("name")
	username, exists := c.Get("username")
	if !exists {
		c.JSON(http.StatusForbidden, gin.H{"error": "Unauthorized"})
		return
	}

	postService := service.NewPostService(ExtClient, SearchEngine)
	post, err := postService.GetPost(c.Request.Context(), name)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "post not found"})
		return
	}

	if post.GetOwner() != username.(string) {
		c.JSON(http.StatusNotFound, gin.H{"error": "post not found"})
		return
	}

	post, err = postService.UnpublishPost(c.Request.Context(), name)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, postService.ConvertToHaloFormat(*post))
}

func RecycleMyPost(c *gin.Context) {
	name := c.Param("name")
	username, exists := c.Get("username")
	if !exists {
		c.JSON(http.StatusForbidden, gin.H{"error": "Unauthorized"})
		return
	}

	postService := service.NewPostService(ExtClient, SearchEngine)
	post, err := postService.GetPost(c.Request.Context(), name)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "post not found"})
		return
	}

	if post.GetOwner() != username.(string) {
		c.JSON(http.StatusNotFound, gin.H{"error": "post not found"})
		return
	}

	post, err = postService.UnpublishPost(c.Request.Context(), name)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, postService.ConvertToHaloFormat(*post))
}
