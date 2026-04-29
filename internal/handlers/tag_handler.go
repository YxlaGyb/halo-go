package handlers

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"

	"openolah/internal/extension/content"
	"openolah/internal/extension/resource"
)

func ListTags(c *gin.Context) {
	opts := resource.ListOptions{
		Page:     parseIntQuery(c, "page", 1),
		PageSize: parseIntQuery(c, "size", 100),
	}

	tags, err := listTags(c.Request.Context(), opts)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	items := make([]interface{}, len(tags))
	for i, tag := range tags {
		items[i] = convertTagToHaloFormat(tag)
	}

	c.JSON(http.StatusOK, gin.H{
		"items": items,
		"total": len(tags),
	})
}

func CreateTag(c *gin.Context) {
	var req struct {
		APIVersion string `json:"apiVersion"`
		Kind       string `json:"kind"`
		Metadata   struct {
			Name         string `json:"name"`
			GenerateName string `json:"generateName"`
		} `json:"metadata"`
		Spec struct {
			DisplayName string `json:"displayName"`
			Slug        string `json:"slug"`
			Color       string `json:"color"`
			Cover       string `json:"cover"`
		} `json:"spec"`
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

	spec := content.TagSpec{
		DisplayName: req.Spec.DisplayName,
		Slug:        req.Spec.Slug,
		Color:       req.Spec.Color,
		Cover:       req.Spec.Cover,
	}

	tag, err := createTag(c.Request.Context(), name, spec)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, convertTagToHaloFormat(*tag))
}

func GetTag(c *gin.Context) {
	name := c.Param("id")
	if name == "" {
		name = c.Param("name")
	}

	tag, err := getTag(c.Request.Context(), name)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "tag not found"})
		return
	}

	c.JSON(http.StatusOK, convertTagToHaloFormat(*tag))
}

func UpdateTag(c *gin.Context) {
	name := c.Param("id")
	if name == "" {
		name = c.Param("name")
	}

	tag, err := getTag(c.Request.Context(), name)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "tag not found"})
		return
	}

	var req struct {
		Spec struct {
			DisplayName string `json:"displayName"`
			Slug        string `json:"slug"`
			Color       string `json:"color"`
			Cover       string `json:"cover"`
		} `json:"spec"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	tag.Spec.DisplayName = req.Spec.DisplayName
	tag.Spec.Slug = req.Spec.Slug
	tag.Spec.Color = req.Spec.Color
	tag.Spec.Cover = req.Spec.Cover

	if err := updateExtension(c.Request.Context(), tag); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, convertTagToHaloFormat(*tag))
}

func DeleteTag(c *gin.Context) {
	name := c.Param("id")
	if name == "" {
		name = c.Param("name")
	}

	gvk := resource.GroupVersionKind{
		Group:   content.TagGroup,
		Version: content.TagVersion,
		Kind:    content.TagKind,
	}

	if err := deleteExtension(c.Request.Context(), name, gvk); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusNoContent, nil)
}

func convertTagToHaloFormat(tag content.Tag) map[string]interface{} {
	return map[string]interface{}{
		"apiVersion": content.TagGroup + "/" + content.TagVersion,
		"kind":       content.TagKind,
		"metadata": map[string]interface{}{
			"name":              tag.Metadata.Name,
			"creationTimestamp": tag.Metadata.CreationTimestamp,
			"labels":            tag.Metadata.Labels,
		},
		"spec": map[string]interface{}{
			"displayName": tag.Spec.DisplayName,
			"slug":        tag.Spec.Slug,
			"color":       tag.Spec.Color,
			"cover":       tag.Spec.Cover,
		},
		"status": tag.Status,
	}
}
