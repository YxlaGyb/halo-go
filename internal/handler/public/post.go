package public

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"openolah/internal/extension/content"
	"openolah/internal/extension/resource"
	"openolah/internal/handler/shared"
)

func ListPublicPosts(c *gin.Context) {
	opts := resource.ListOptions{
		Page:     shared.ParseIntQuery(c, "page", 1),
		PageSize: shared.ParseIntQuery(c, "size", 10),
	}

	postGVK := resource.GroupVersionKind{
		Group:   content.PostGroup,
		Version: content.PostVersion,
		Kind:    content.PostKind,
	}

	exts, err := shared.ListExtensions(c.Request.Context(), postGVK, opts)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	items := make([]interface{}, 0)
	for _, ext := range exts {
		if post, ok := ext.(*content.Post); ok {
			if post.Spec.Publish {
				items = append(items, convertPostToPublicFormat(*post))
			}
		}
	}

	c.JSON(http.StatusOK, gin.H{
		"items": items,
		"total": len(items),
	})
}

func GetPublicPost(c *gin.Context) {
	id := c.Param("id")

	post := content.NewPost("")
	if err := shared.GetExtension(c.Request.Context(), id, post); err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "post not found"})
		return
	}

	if !post.Spec.Publish {
		c.JSON(http.StatusNotFound, gin.H{"error": "post not found"})
		return
	}

	c.JSON(http.StatusOK, convertPostToPublicFormat(*post))
}

func ListPublicTags(c *gin.Context) {
	opts := resource.ListOptions{
		Page:     shared.ParseIntQuery(c, "page", 1),
		PageSize: shared.ParseIntQuery(c, "size", 100),
	}

	tagGVK := resource.GroupVersionKind{
		Group:   content.TagGroup,
		Version: content.TagVersion,
		Kind:    content.TagKind,
	}

	exts, err := shared.ListExtensions(c.Request.Context(), tagGVK, opts)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	items := make([]interface{}, 0)
	for _, ext := range exts {
		if tag, ok := ext.(*content.Tag); ok {
			items = append(items, convertTagToPublicFormat(*tag))
		}
	}

	c.JSON(http.StatusOK, gin.H{
		"items": items,
		"total": len(items),
	})
}

func ListPublicPostsByCategory(c *gin.Context) {
	categoryID := c.Param("id")

	opts := resource.ListOptions{
		Page:     shared.ParseIntQuery(c, "page", 1),
		PageSize: shared.ParseIntQuery(c, "size", 10),
	}

	postGVK := resource.GroupVersionKind{
		Group:   content.PostGroup,
		Version: content.PostVersion,
		Kind:    content.PostKind,
	}

	exts, err := shared.ListExtensions(c.Request.Context(), postGVK, opts)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	items := make([]interface{}, 0)
	for _, ext := range exts {
		if post, ok := ext.(*content.Post); ok {
			if post.Spec.Publish {
				for _, cat := range post.Spec.Categories {
					if cat == categoryID {
						items = append(items, convertPostToPublicFormat(*post))
						break
					}
				}
			}
		}
	}

	c.JSON(http.StatusOK, gin.H{
		"items": items,
		"total": len(items),
	})
}

func ListPublicPostsByTag(c *gin.Context) {
	tagID := c.Param("id")

	opts := resource.ListOptions{
		Page:     shared.ParseIntQuery(c, "page", 1),
		PageSize: shared.ParseIntQuery(c, "size", 10),
	}

	postGVK := resource.GroupVersionKind{
		Group:   content.PostGroup,
		Version: content.PostVersion,
		Kind:    content.PostKind,
	}

	exts, err := shared.ListExtensions(c.Request.Context(), postGVK, opts)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	items := make([]interface{}, 0)
	for _, ext := range exts {
		if post, ok := ext.(*content.Post); ok {
			if post.Spec.Publish {
				for _, tag := range post.Spec.Tags {
					if tag == tagID {
						items = append(items, convertPostToPublicFormat(*post))
						break
					}
				}
			}
		}
	}

	c.JSON(http.StatusOK, gin.H{
		"items": items,
		"total": len(items),
	})
}

func convertPostToPublicFormat(post content.Post) map[string]interface{} {
	return map[string]interface{}{
		"apiVersion": content.PostGroup + "/" + content.PostVersion,
		"kind":       content.PostKind,
		"metadata": map[string]interface{}{
			"name":              post.Metadata.Name,
			"creationTimestamp": post.Metadata.CreationTimestamp,
		},
		"spec": map[string]interface{}{
			"title":        post.Spec.Title,
			"slug":         post.Spec.Slug,
			"excerpt":      post.Spec.Excerpt,
			"categories":   post.Spec.Categories,
			"tags":         post.Spec.Tags,
			"publish":      post.Spec.Publish,
			"publishTime":  post.Spec.PublishTime,
			"pinned":       post.Spec.Pinned,
			"allowComment": post.Spec.AllowComment,
		},
	}
}

func convertTagToPublicFormat(tag content.Tag) map[string]interface{} {
	return map[string]interface{}{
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
		},
	}
}
