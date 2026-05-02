package console

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"openolah/internal/extension/resource"
	"openolah/internal/extension/security"
	"openolah/internal/handler/shared"
	"openolah/internal/service"
)

type RoleHandler struct {
	roleService service.RoleService
}

func NewRoleHandler(roleService service.RoleService) *RoleHandler {
	return &RoleHandler{roleService: roleService}
}

func (h *RoleHandler) ListRoles(c *gin.Context) {
	opts := resource.ListOptions{
		Page:     shared.ParseIntQuery(c, "page", 1),
		PageSize: shared.ParseIntQuery(c, "size", 100),
	}

	roles, err := h.roleService.ListRoles(c.Request.Context(), opts)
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

func (h *RoleHandler) GetRole(c *gin.Context) {
	name := c.Param("name")

	role, err := h.roleService.GetRole(c.Request.Context(), name)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "role not found"})
		return
	}

	c.JSON(http.StatusOK, convertRoleToHaloFormat(*role))
}

func (h *RoleHandler) CreateRole(c *gin.Context) {
	var req struct {
		APIVersion string `json:"apiVersion"`
		Kind       string `json:"kind"`
		Metadata   struct {
			Name string `json:"name"`
		} `json:"metadata"`
		Spec struct {
			DisplayName string               `json:"displayName"`
			Namespaced  bool                 `json:"namespaced"`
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

	role := security.NewRole(name)
	role.Spec = security.RoleSpec{
		DisplayName: req.Spec.DisplayName,
		Namespaced:  req.Spec.Namespaced,
		Rules:       req.Spec.Rules,
	}

	if err := h.roleService.CreateRole(c.Request.Context(), role); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, convertRoleToHaloFormat(*role))
}

func (h *RoleHandler) UpdateRole(c *gin.Context) {
	name := c.Param("name")

	role, err := h.roleService.GetRole(c.Request.Context(), name)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "role not found"})
		return
	}

	var req struct {
		Spec struct {
			DisplayName string               `json:"displayName"`
			Namespaced  bool                 `json:"namespaced"`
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

	if err := h.roleService.UpdateRole(c.Request.Context(), role); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, convertRoleToHaloFormat(*role))
}

func (h *RoleHandler) DeleteRole(c *gin.Context) {
	name := c.Param("name")

	if err := h.roleService.DeleteRole(c.Request.Context(), name); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "deleted"})
}

func convertRoleToHaloFormat(role security.Role) map[string]interface{} {
	annotations := role.Metadata.GetAnnotations()
	if _, ok := annotations["rbac.authorization.halo.run/display-name"]; !ok {
		if role.Spec.DisplayName != "" {
			annotations["rbac.authorization.halo.run/display-name"] = role.Spec.DisplayName
		}
	}

	metadata := map[string]interface{}{
		"name":              role.Metadata.Name,
		"creationTimestamp": role.Metadata.CreationTimestamp,
		"labels":            role.Metadata.GetLabels(),
		"annotations":       annotations,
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
