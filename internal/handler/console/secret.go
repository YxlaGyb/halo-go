package console

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"openolah/internal/extension/resource"
	"openolah/internal/extension/settings"
	"openolah/internal/handler/shared"
)

func ListSecrets(c *gin.Context) {
	opts := resource.ListOptions{
		Page:     shared.ParseIntQuery(c, "page", 1),
		PageSize: shared.ParseIntQuery(c, "size", 100),
	}

	gvk := resource.GroupVersionKind{
		Group:   settings.SecretGroup,
		Version: settings.SecretVersion,
		Kind:    settings.SecretKind,
	}

	exts, err := shared.ListExtensions(c.Request.Context(), gvk, opts)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	items := make([]interface{}, len(exts))
	for i, ext := range exts {
		if s, ok := ext.(*settings.Secret); ok {
			items[i] = convertSecretToHaloFormat(*s)
		}
	}

	c.JSON(http.StatusOK, gin.H{
		"items": items,
		"total": len(items),
	})
}

func GetSecret(c *gin.Context) {
	name := c.Param("name")

	secret := &settings.Secret{}
	if err := shared.GetExtension(c.Request.Context(), name, secret); err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "secret not found"})
		return
	}

	c.JSON(http.StatusOK, convertSecretToHaloFormat(*secret))
}

func CreateSecret(c *gin.Context) {
	var req struct {
		APIVersion string `json:"apiVersion"`
		Kind       string `json:"kind"`
		Metadata   struct {
			Name string `json:"name"`
		} `json:"metadata"`
		Data map[string]string `json:"data"`
		Type string            `json:"type"`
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

	secret := settings.NewSecret(name)
	secret.Data = req.Data
	secret.Type = req.Type

	if err := shared.CreateExtension(c.Request.Context(), secret); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, convertSecretToHaloFormat(*secret))
}

func UpdateSecret(c *gin.Context) {
	name := c.Param("name")

	secret := &settings.Secret{}
	if err := shared.GetExtension(c.Request.Context(), name, secret); err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "secret not found"})
		return
	}

	var req struct {
		Data map[string]string `json:"data"`
		Type string            `json:"type"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	secret.Data = req.Data
	secret.Type = req.Type

	if err := shared.UpdateExtension(c.Request.Context(), secret); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, convertSecretToHaloFormat(*secret))
}

func DeleteSecret(c *gin.Context) {
	name := c.Param("name")

	gvk := resource.GroupVersionKind{
		Group:   settings.SecretGroup,
		Version: settings.SecretVersion,
		Kind:    settings.SecretKind,
	}

	if err := shared.DeleteExtension(c.Request.Context(), name, gvk); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "deleted"})
}

func convertSecretToHaloFormat(secret settings.Secret) map[string]interface{} {
	return map[string]interface{}{
		"apiVersion": settings.SecretGroup + "/" + settings.SecretVersion,
		"kind":       settings.SecretKind,
		"metadata": map[string]interface{}{
			"name":              secret.Metadata.Name,
			"creationTimestamp": secret.Metadata.CreationTimestamp,
			"labels":            secret.Metadata.Labels,
		},
		"data": secret.Data,
		"type": secret.Type,
	}
}
