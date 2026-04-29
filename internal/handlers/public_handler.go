package handlers

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"openolah/internal/extension/content"
	"openolah/internal/extension/resource"
)

func ListPublicPosts(c *gin.Context) {
	opts := resource.ListOptions{
		Page:     parseIntQuery(c, "page", 1),
		PageSize: parseIntQuery(c, "size", 20),
	}

	posts, _, err := listPosts(c.Request.Context(), opts)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	items := make([]interface{}, 0)
	for _, post := range posts {
		if post.Spec.Publish && !post.Spec.Deleted {
			items = append(items, convertPostToHaloFormat(post))
		}
	}

	c.JSON(http.StatusOK, gin.H{
		"items": items,
		"total": len(items),
		"page":  opts.Page,
		"size":  opts.PageSize,
	})
}

func GetPublicPost(c *gin.Context) {
	name := c.Param("id")

	post, err := getPost(c.Request.Context(), name)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "post not found"})
		return
	}

	if !post.Spec.Publish || post.Spec.Deleted {
		c.JSON(http.StatusNotFound, gin.H{"error": "post not found"})
		return
	}

	c.JSON(http.StatusOK, convertPostToHaloFormat(*post))
}

func ListPublicCategories(c *gin.Context) {
	opts := resource.ListOptions{
		Page:     parseIntQuery(c, "page", 1),
		PageSize: parseIntQuery(c, "size", 20),
	}

	categories, err := listCategories(c.Request.Context(), opts)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	items := make([]interface{}, len(categories))
	for i, cat := range categories {
		items[i] = map[string]interface{}{
			"apiVersion": content.CategoryGroup + "/" + content.CategoryVersion,
			"kind":       content.CategoryKind,
			"metadata": map[string]interface{}{
				"name":              cat.Metadata.Name,
				"creationTimestamp": cat.Metadata.CreationTimestamp,
			},
			"spec": map[string]interface{}{
				"displayName": cat.Spec.DisplayName,
				"slug":        cat.Spec.Slug,
				"description": cat.Spec.Description,
				"cover":       cat.Spec.Cover,
				"priority":    cat.Spec.Priority,
			},
		}
	}

	c.JSON(http.StatusOK, gin.H{
		"items": items,
		"total": len(items),
	})
}

func ListPublicTags(c *gin.Context) {
	opts := resource.ListOptions{
		Page:     parseIntQuery(c, "page", 1),
		PageSize: parseIntQuery(c, "size", 20),
	}

	tags, err := listTags(c.Request.Context(), opts)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	items := make([]interface{}, len(tags))
	for i, tag := range tags {
		items[i] = map[string]interface{}{
			"apiVersion": content.TagGroup + "/" + content.TagVersion,
			"kind":       content.TagKind,
			"metadata": map[string]interface{}{
				"name":              tag.Metadata.Name,
				"creationTimestamp": tag.Metadata.CreationTimestamp,
			},
			"spec": map[string]interface{}{
				"displayName": tag.Spec.DisplayName,
				"slug":        tag.Spec.Slug,
				"cover":       tag.Spec.Cover,
			},
		}
	}

	c.JSON(http.StatusOK, gin.H{
		"items": items,
		"total": len(items),
	})
}

func ListPublicPostsByCategory(c *gin.Context) {
	categoryName := c.Param("id")

	opts := resource.ListOptions{
		Page:     parseIntQuery(c, "page", 1),
		PageSize: parseIntQuery(c, "size", 20),
	}

	posts, _, err := listPosts(c.Request.Context(), opts)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	items := make([]interface{}, 0)
	for _, post := range posts {
		if !post.Spec.Publish || post.Spec.Deleted {
			continue
		}
		for _, cat := range post.Spec.Categories {
			if cat == categoryName {
				items = append(items, convertPostToHaloFormat(post))
				break
			}
		}
	}

	c.JSON(http.StatusOK, gin.H{
		"items": items,
		"total": len(items),
	})
}

func ListPublicPostsByTag(c *gin.Context) {
	tagName := c.Param("id")

	opts := resource.ListOptions{
		Page:     parseIntQuery(c, "page", 1),
		PageSize: parseIntQuery(c, "size", 20),
	}

	posts, _, err := listPosts(c.Request.Context(), opts)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	items := make([]interface{}, 0)
	for _, post := range posts {
		if !post.Spec.Publish || post.Spec.Deleted {
			continue
		}
		for _, tag := range post.Spec.Tags {
			if tag == tagName {
				items = append(items, convertPostToHaloFormat(post))
				break
			}
		}
	}

	c.JSON(http.StatusOK, gin.H{
		"items": items,
		"total": len(items),
	})
}
