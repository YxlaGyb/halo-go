package console

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"openolah/internal/extension/resource"
	"openolah/internal/extension/settings"
	"openolah/internal/handler/shared"
)

func ListAnnotationSettings(c *gin.Context) {
	opts := resource.ListOptions{
		Page:     shared.ParseIntQuery(c, "page", 1),
		PageSize: shared.ParseIntQuery(c, "size", 100),
	}

	gvk := resource.GroupVersionKind{
		Group:   settings.AnnotationSettingGroup,
		Version: settings.AnnotationSettingVersion,
		Kind:    settings.AnnotationSettingKind,
	}

	exts, err := shared.ListExtensions(c.Request.Context(), gvk, opts)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	items := make([]interface{}, len(exts))
	for i, ext := range exts {
		if s, ok := ext.(*settings.AnnotationSetting); ok {
			items[i] = convertAnnotationSettingToHaloFormat(*s)
		}
	}

	c.JSON(http.StatusOK, items)
}

func GetAnnotationSetting(c *gin.Context) {
	name := c.Param("name")

	s := &settings.AnnotationSetting{}
	if err := shared.GetExtension(c.Request.Context(), name, s); err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "annotation setting not found"})
		return
	}

	c.JSON(http.StatusOK, convertAnnotationSettingToHaloFormat(*s))
}

func CreateAnnotationSetting(c *gin.Context) {
	var req struct {
		APIVersion string `json:"apiVersion"`
		Kind       string `json:"kind"`
		Metadata   struct {
			Name string `json:"name"`
		} `json:"metadata"`
		Spec settings.AnnotationSettingSpec `json:"spec"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	name := req.Metadata.Name
	if name == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "name is required"})
		return
	}

	s := settings.NewAnnotationSetting(name)
	s.Spec = req.Spec

	if err := shared.CreateExtension(c.Request.Context(), s); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, convertAnnotationSettingToHaloFormat(*s))
}

func UpdateAnnotationSetting(c *gin.Context) {
	name := c.Param("name")

	s := &settings.AnnotationSetting{}
	if err := shared.GetExtension(c.Request.Context(), name, s); err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "annotation setting not found"})
		return
	}

	var req struct {
		Spec settings.AnnotationSettingSpec `json:"spec"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	s.Spec = req.Spec

	if err := shared.UpdateExtension(c.Request.Context(), s); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, convertAnnotationSettingToHaloFormat(*s))
}

func DeleteAnnotationSetting(c *gin.Context) {
	name := c.Param("name")

	gvk := resource.GroupVersionKind{
		Group:   settings.AnnotationSettingGroup,
		Version: settings.AnnotationSettingVersion,
		Kind:    settings.AnnotationSettingKind,
	}

	if err := shared.DeleteExtension(c.Request.Context(), name, gvk); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "deleted"})
}

func convertAnnotationSettingToHaloFormat(s settings.AnnotationSetting) map[string]interface{} {
	return map[string]interface{}{
		"apiVersion": settings.AnnotationSettingGroup + "/" + settings.AnnotationSettingVersion,
		"kind":       settings.AnnotationSettingKind,
		"metadata": map[string]interface{}{
			"name":              s.Metadata.Name,
			"creationTimestamp": s.Metadata.CreationTimestamp,
		},
		"spec": s.Spec,
	}
}
