package console

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"openolah/internal/extension/resource"
	"openolah/internal/extension/security"
	"openolah/internal/handler/shared"
)

func ListRoles(c *gin.Context) {
	opts := resource.ListOptions{
		Page:     shared.ParseIntQuery(c, "page", 1),
		PageSize: shared.ParseIntQuery(c, "size", 100),
	}

	gvk := resource.GroupVersionKind{
		Group:   security.RoleGroup,
		Version: security.RoleVersion,
		Kind:    security.RoleKind,
	}

	exts, err := shared.ListExtensions(c.Request.Context(), gvk, opts)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	items := make([]interface{}, len(exts))
	for i, ext := range exts {
		if role, ok := ext.(*security.Role); ok {
			items[i] = convertRoleToHaloFormat(*role)
		}
	}

	c.JSON(http.StatusOK, gin.H{
		"items": items,
		"total": len(items),
	})
}

func GetRole(c *gin.Context) {
	name := c.Param("name")

	role := security.NewRole("")
	if err := shared.GetExtension(c.Request.Context(), name, role); err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "role not found"})
		return
	}

	c.JSON(http.StatusOK, convertRoleToHaloFormat(*role))
}

func CreateRole(c *gin.Context) {
	var req struct {
		APIVersion string `json:"apiVersion"`
		Kind       string `json:"kind"`
		Metadata   struct {
			Name string `json:"name"`
		} `json:"metadata"`
		Spec security.RoleSpec `json:"spec"`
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

	role := security.NewRole(name)
	role.Spec = req.Spec

	if err := shared.CreateExtension(c.Request.Context(), role); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, convertRoleToHaloFormat(*role))
}

func UpdateRole(c *gin.Context) {
	name := c.Param("name")

	role := security.NewRole("")
	if err := shared.GetExtension(c.Request.Context(), name, role); err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "role not found"})
		return
	}

	var req struct {
		Spec security.RoleSpec `json:"spec"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	role.Spec = req.Spec

	if err := shared.UpdateExtension(c.Request.Context(), role); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, convertRoleToHaloFormat(*role))
}

func DeleteRole(c *gin.Context) {
	name := c.Param("name")

	gvk := resource.GroupVersionKind{
		Group:   security.RoleGroup,
		Version: security.RoleVersion,
		Kind:    security.RoleKind,
	}

	if err := shared.DeleteExtension(c.Request.Context(), name, gvk); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "deleted"})
}
