package console

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"openolah/internal/extension/resource"
	"openolah/internal/extension/settings"
	"openolah/internal/handler/shared"
)

func ListConfigMaps(c *gin.Context) {
	opts := resource.ListOptions{
		Page:     shared.ParseIntQuery(c, "page", 1),
		PageSize: shared.ParseIntQuery(c, "size", 100),
	}

	gvk := resource.GroupVersionKind{
		Group:   settings.ConfigMapGroup,
		Version: settings.ConfigMapVersion,
		Kind:    settings.ConfigMapKind,
	}

	exts, err := shared.ListExtensions(c.Request.Context(), gvk, opts)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	items := make([]interface{}, len(exts))
	for i, ext := range exts {
		if cm, ok := ext.(*settings.ConfigMap); ok {
			items[i] = convertConfigMapToHaloFormat(*cm)
		}
	}

	c.JSON(http.StatusOK, gin.H{
		"items": items,
		"total": len(items),
	})
}

func GetConfigMap(c *gin.Context) {
	name := c.Param("name")

	cm := settings.NewConfigMap(name)
	if err := shared.GetExtension(c.Request.Context(), name, cm); err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "configmap not found"})
		return
	}

	c.JSON(http.StatusOK, convertConfigMapToHaloFormat(*cm))
}

func CreateConfigMap(c *gin.Context) {
	var req struct {
		APIVersion string `json:"apiVersion"`
		Kind       string `json:"kind"`
		Metadata   struct {
			Name string `json:"name"`
		} `json:"metadata"`
		Data map[string]string `json:"data"`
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

	cm := settings.NewConfigMap(name)
	cm.Data = req.Data

	if err := shared.CreateExtension(c.Request.Context(), cm); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, convertConfigMapToHaloFormat(*cm))
}

func UpdateConfigMap(c *gin.Context) {
	name := c.Param("name")

	cm := settings.NewConfigMap(name)
	if err := shared.GetExtension(c.Request.Context(), name, cm); err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "configmap not found"})
		return
	}

	var req struct {
		Data map[string]string `json:"data"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	cm.Data = req.Data

	if err := shared.UpdateExtension(c.Request.Context(), cm); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, convertConfigMapToHaloFormat(*cm))
}

func DeleteConfigMap(c *gin.Context) {
	name := c.Param("name")

	gvk := resource.GroupVersionKind{
		Group:   settings.ConfigMapGroup,
		Version: settings.ConfigMapVersion,
		Kind:    settings.ConfigMapKind,
	}

	if err := shared.DeleteExtension(c.Request.Context(), name, gvk); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "deleted"})
}

func convertConfigMapToHaloFormat(cm settings.ConfigMap) map[string]interface{} {
	return map[string]interface{}{
		"apiVersion": settings.ConfigMapGroup + "/" + settings.ConfigMapVersion,
		"kind":       settings.ConfigMapKind,
		"metadata": map[string]interface{}{
			"name":              cm.Metadata.Name,
			"creationTimestamp": cm.Metadata.CreationTimestamp,
			"labels":            cm.Metadata.Labels,
		},
		"data": cm.Data,
	}
}
