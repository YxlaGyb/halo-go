package api

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"openolah/internal/extension/plugin"
	"openolah/internal/extension/resource"
	"openolah/internal/handler/shared"
)

func ListPlugins(c *gin.Context) {
	gvk := resource.GroupVersionKind{
		Group:   plugin.PluginGroup,
		Version: plugin.PluginVersion,
		Kind:    plugin.PluginKind,
	}

	items, err := shared.ListExtensions(c.Request.Context(), gvk, resource.ListOptions{})
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"items": items,
		"total": len(items),
	})
}

func GetPlugin(c *gin.Context) {
	name := c.Param("name")

	p := plugin.NewPlugin("")
	if err := shared.GetExtension(c.Request.Context(), name, p); err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "plugin not found"})
		return
	}

	c.JSON(http.StatusOK, convertPluginToHaloFormat(*p))
}

func convertPluginToHaloFormat(p plugin.Plugin) map[string]interface{} {
	return map[string]interface{}{
		"apiVersion": plugin.PluginGroup + "/" + plugin.PluginVersion,
		"kind":       plugin.PluginKind,
		"metadata": map[string]interface{}{
			"name":              p.Metadata.Name,
			"creationTimestamp": p.Metadata.CreationTimestamp,
			"labels":            p.Metadata.Labels,
		},
		"spec": map[string]interface{}{
			"displayName": p.Spec.DisplayName,
			"version":     p.Spec.Version,
			"author":      p.Spec.Author,
			"description": p.Spec.Description,
			"logo":        p.Spec.Logo,
			"website":     p.Spec.Website,
			"repo":        p.Spec.Repo,
			"requires":    p.Spec.Requires,
			"enabled":     p.Spec.Enabled,
			"configMapName": p.Spec.ConfigMapName,
			"settingName":   p.Spec.SettingName,
		},
		"status": map[string]interface{}{
			"phase": p.Status.Phase,
		},
	}
}
