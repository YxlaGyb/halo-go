package console

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"

	"openolah/internal/extension/content"
	"openolah/internal/extension/resource"
	"openolah/internal/handler/shared"
)

func ListTags(c *gin.Context) {
	opts := resource.ListOptions{
		Page:     shared.ParseIntQuery(c, "page", 1),
		PageSize: shared.ParseIntQuery(c, "size", 100),
	}

	gvk := resource.GroupVersionKind{
		Group:   content.TagGroup,
		Version: content.TagVersion,
		Kind:    content.TagKind,
	}

	exts, err := shared.ListExtensions(c.Request.Context(), gvk, opts)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	items := make([]interface{}, len(exts))
	for i, ext := range exts {
		if tag, ok := ext.(*content.Tag); ok {
			items[i] = convertTagToHaloFormat(*tag)
		}
	}

	c.JSON(http.StatusOK, gin.H{
		"items": items,
		"total": len(items),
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

	tag := content.NewTag(name)
	tag.Spec = content.TagSpec{
		DisplayName: req.Spec.DisplayName,
		Slug:        req.Spec.Slug,
		Color:       req.Spec.Color,
		Cover:       req.Spec.Cover,
	}

	if err := shared.CreateExtension(c.Request.Context(), tag); err != nil {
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

	tag := content.NewTag("")
	if err := shared.GetExtension(c.Request.Context(), name, tag); err != nil {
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

	tag := content.NewTag("")
	if err := shared.GetExtension(c.Request.Context(), name, tag); err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "tag not found"})
		return
	}

	var req struct {
		Spec content.TagSpec `json:"spec"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	tag.Spec = req.Spec

	if err := shared.UpdateExtension(c.Request.Context(), tag); err != nil {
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

	if err := shared.DeleteExtension(c.Request.Context(), name, gvk); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "deleted"})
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
	}
}
