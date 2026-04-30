package handlers

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"openolah/internal/extension/resource"
	"openolah/internal/extension/security"
)

func ListRoles(c *gin.Context) {
	opts := resource.ListOptions{
		Page:     parseIntQuery(c, "page", 1),
		PageSize: parseIntQuery(c, "size", 100),
	}

	roles, err := listRoles(c.Request.Context(), opts)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	items := make([]interface{}, len(roles))
	for i, role := range roles {
		items[i] = convertRoleToHaloFormat(role)
	}

	c.JSON(http.StatusOK, gin.H{
		"items": items,
		"total": len(roles),
		"page":  opts.Page,
		"size":  opts.PageSize,
	})
}

func GetRole(c *gin.Context) {
	name := c.Param("name")

	role, err := getRole(c.Request.Context(), name)
	if err != nil {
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
		Spec struct {
			DisplayName string              `json:"displayName"`
			Namespaced  bool                `json:"namespaced"`
			Rules       []security.PolicyRule `json:"rules"`
		} `json:"spec"`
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

	spec := security.RoleSpec{
		DisplayName: req.Spec.DisplayName,
		Namespaced:  req.Spec.Namespaced,
		Rules:       req.Spec.Rules,
	}

	role, err := createRole(c.Request.Context(), name, spec)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, convertRoleToHaloFormat(*role))
}

func UpdateRole(c *gin.Context) {
	name := c.Param("name")

	role, err := getRole(c.Request.Context(), name)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "role not found"})
		return
	}

	var req struct {
		Spec struct {
			DisplayName string              `json:"displayName"`
			Namespaced  bool                `json:"namespaced"`
			Rules       []security.PolicyRule `json:"rules"`
		} `json:"spec"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	role.Spec.DisplayName = req.Spec.DisplayName
	role.Spec.Namespaced = req.Spec.Namespaced
	role.Spec.Rules = req.Spec.Rules

	if err := updateExtension(c.Request.Context(), role); err != nil {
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

	if err := deleteExtension(c.Request.Context(), name, gvk); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "deleted"})
}

func convertRoleToHaloFormat(role security.Role) map[string]interface{} {
	metadata := map[string]interface{}{
		"name":              role.Metadata.Name,
		"creationTimestamp": role.Metadata.CreationTimestamp,
		"labels":            role.Metadata.GetLabels(),
		"annotations":       role.Metadata.GetAnnotations(),
	}
	
	return map[string]interface{}{
		"apiVersion": security.RoleGroup + "/" + security.RoleVersion,
		"kind":       security.RoleKind,
		"metadata":   metadata,
		"spec": map[string]interface{}{
			"displayName": role.Spec.DisplayName,
			"namespaced":  role.Spec.Namespaced,
			"rules":       role.Spec.Rules,
		},
	}
}
