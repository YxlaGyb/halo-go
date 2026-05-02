package console

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"openolah/internal/extension/resource"
	"openolah/internal/extension/security"
	"openolah/internal/handler/shared"
	"openolah/internal/service"
)

type RoleBindingHandler struct {
	roleBindingService service.RoleBindingService
}

func NewRoleBindingHandler(roleBindingService service.RoleBindingService) *RoleBindingHandler {
	return &RoleBindingHandler{roleBindingService: roleBindingService}
}

func (h *RoleBindingHandler) ListRoleBindings(c *gin.Context) {
	opts := resource.ListOptions{
		Page:     shared.ParseIntQuery(c, "page", 1),
		PageSize: shared.ParseIntQuery(c, "size", 100),
	}

	bindings, err := h.roleBindingService.ListRoleBindings(c.Request.Context(), opts)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	items := make([]interface{}, len(bindings))
	for i, b := range bindings {
		items[i] = convertRoleBindingToHaloFormat(b)
	}

	c.JSON(http.StatusOK, gin.H{
		"items": items,
		"total": len(bindings),
	})
}

func (h *RoleBindingHandler) GetRoleBinding(c *gin.Context) {
	name := c.Param("name")

	binding, err := h.roleBindingService.GetRoleBinding(c.Request.Context(), name)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "rolebinding not found"})
		return
	}

	c.JSON(http.StatusOK, convertRoleBindingToHaloFormat(*binding))
}

func (h *RoleBindingHandler) CreateRoleBinding(c *gin.Context) {
	var req struct {
		APIVersion string `json:"apiVersion"`
		Kind       string `json:"kind"`
		Metadata   struct {
			Name string `json:"name"`
		} `json:"metadata"`
		Spec struct {
			RoleRef  security.RoleRef   `json:"roleRef"`
			Subjects []security.Subject `json:"subjects"`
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

	binding := security.NewRoleBinding(name)
	binding.Spec = security.RoleBindingSpec{
		RoleRef:  req.Spec.RoleRef,
		Subjects: req.Spec.Subjects,
	}

	if err := h.roleBindingService.CreateRoleBinding(c.Request.Context(), binding); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, convertRoleBindingToHaloFormat(*binding))
}

func (h *RoleBindingHandler) UpdateRoleBinding(c *gin.Context) {
	name := c.Param("name")

	binding, err := h.roleBindingService.GetRoleBinding(c.Request.Context(), name)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "rolebinding not found"})
		return
	}

	var req struct {
		Spec struct {
			RoleRef  security.RoleRef   `json:"roleRef"`
			Subjects []security.Subject `json:"subjects"`
		} `json:"spec"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	binding.Spec.RoleRef = req.Spec.RoleRef
	binding.Spec.Subjects = req.Spec.Subjects

	if err := h.roleBindingService.UpdateRoleBinding(c.Request.Context(), binding); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, convertRoleBindingToHaloFormat(*binding))
}

func (h *RoleBindingHandler) DeleteRoleBinding(c *gin.Context) {
	name := c.Param("name")

	if err := h.roleBindingService.DeleteRoleBinding(c.Request.Context(), name); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "deleted"})
}

func convertRoleBindingToHaloFormat(binding security.RoleBinding) map[string]interface{} {
	return map[string]interface{}{
		"apiVersion": security.RoleBindingGroup + "/" + security.RoleBindingVersion,
		"kind":       security.RoleBindingKind,
		"metadata": map[string]interface{}{
			"name":              binding.Metadata.Name,
			"creationTimestamp": binding.Metadata.CreationTimestamp,
			"labels":            binding.Metadata.Labels,
		},
		"spec": map[string]interface{}{
			"roleRef":  binding.Spec.RoleRef,
			"subjects": binding.Spec.Subjects,
		},
	}
}

var defaultRoleBindingHandler *RoleBindingHandler

func init() {
	defaultRoleBindingHandler = &RoleBindingHandler{}
}

func ListRoleBindings(c *gin.Context) {
	defaultRoleBindingHandler.ListRoleBindings(c)
}

func GetRoleBinding(c *gin.Context) {
	defaultRoleBindingHandler.GetRoleBinding(c)
}

func CreateRoleBinding(c *gin.Context) {
	defaultRoleBindingHandler.CreateRoleBinding(c)
}

func UpdateRoleBinding(c *gin.Context) {
	defaultRoleBindingHandler.UpdateRoleBinding(c)
}

func DeleteRoleBinding(c *gin.Context) {
	defaultRoleBindingHandler.DeleteRoleBinding(c)
}
