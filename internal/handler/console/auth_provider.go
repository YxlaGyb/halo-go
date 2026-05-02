package console

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"openolah/internal/extension/core"
	"openolah/internal/extension/resource"
	"openolah/internal/handler/shared"
)

func ListAuthProviders(c *gin.Context) {
	gvk := resource.GroupVersionKind{
		Group:   core.AuthProviderGroup,
		Version: core.AuthProviderVersion,
		Kind:    core.AuthProviderKind,
	}

	exts, err := shared.ListExtensions(c.Request.Context(), gvk, resource.ListOptions{Page: 1, PageSize: 100})
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	items := make([]interface{}, len(exts))
	for i, ext := range exts {
		if p, ok := ext.(*core.AuthProvider); ok {
			items[i] = convertAuthProviderToListedFormat(*p)
		}
	}

	c.JSON(http.StatusOK, items)
}

func GetAuthProvider(c *gin.Context) {
	name := c.Param("name")

	provider := &core.AuthProvider{}
	if err := shared.GetExtension(c.Request.Context(), name, provider); err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "auth provider not found"})
		return
	}

	c.JSON(http.StatusOK, convertAuthProviderToHaloFormat(*provider))
}

func CreateAuthProvider(c *gin.Context) {
	var req struct {
		APIVersion string                 `json:"apiVersion"`
		Kind       string                 `json:"kind"`
		Metadata   struct{ Name string }  `json:"metadata"`
		Spec       core.AuthProviderSpec `json:"spec"`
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

	provider := core.NewAuthProvider(name)
	provider.Spec = req.Spec

	if err := shared.CreateExtension(c.Request.Context(), provider); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, convertAuthProviderToHaloFormat(*provider))
}

func UpdateAuthProvider(c *gin.Context) {
	name := c.Param("name")

	provider := &core.AuthProvider{}
	if err := shared.GetExtension(c.Request.Context(), name, provider); err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "auth provider not found"})
		return
	}

	var req struct {
		Spec core.AuthProviderSpec `json:"spec"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	provider.Spec = req.Spec

	if err := shared.UpdateExtension(c.Request.Context(), provider); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, convertAuthProviderToHaloFormat(*provider))
}

func DeleteAuthProvider(c *gin.Context) {
	name := c.Param("name")

	gvk := resource.GroupVersionKind{
		Group:   core.AuthProviderGroup,
		Version: core.AuthProviderVersion,
		Kind:    core.AuthProviderKind,
	}

	if err := shared.DeleteExtension(c.Request.Context(), name, gvk); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "deleted"})
}

func EnableAuthProvider(c *gin.Context) {
	name := c.Param("name")

	provider := &core.AuthProvider{}
	if err := shared.GetExtension(c.Request.Context(), name, provider); err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "auth provider not found"})
		return
	}

	provider.Spec.Enabled = true

	if err := shared.UpdateExtension(c.Request.Context(), provider); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "enabled"})
}

func DisableAuthProvider(c *gin.Context) {
	name := c.Param("name")

	provider := &core.AuthProvider{}
	if err := shared.GetExtension(c.Request.Context(), name, provider); err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "auth provider not found"})
		return
	}

	provider.Spec.Enabled = false

	if err := shared.UpdateExtension(c.Request.Context(), provider); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "disabled"})
}

func convertAuthProviderToHaloFormat(provider core.AuthProvider) map[string]interface{} {
	return map[string]interface{}{
		"apiVersion": core.AuthProviderGroup + "/" + core.AuthProviderVersion,
		"kind":       core.AuthProviderKind,
		"metadata": map[string]interface{}{
			"name":              provider.Metadata.Name,
			"creationTimestamp": provider.Metadata.CreationTimestamp,
		},
		"spec": map[string]interface{}{
			"displayName": provider.Spec.DisplayName,
			"enabled":     provider.Spec.Enabled,
			"config":      provider.Spec.Config,
		},
	}
}

func convertAuthProviderToListedFormat(provider core.AuthProvider) map[string]interface{} {
	return map[string]interface{}{
		"apiVersion": core.AuthProviderGroup + "/" + core.AuthProviderVersion,
		"kind":       core.AuthProviderKind,
		"metadata": map[string]interface{}{
			"name":              provider.Metadata.Name,
			"creationTimestamp": provider.Metadata.CreationTimestamp,
		},
		"spec": map[string]interface{}{
			"displayName": provider.Spec.DisplayName,
			"enabled":     provider.Spec.Enabled,
		},
	}
}
