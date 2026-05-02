package console

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"

	"openolah/internal/extension/content"
	"openolah/internal/extension/resource"
	"openolah/internal/handler/shared"
	"openolah/internal/service"
)

type CategoryHandler struct {
	categoryService service.CategoryService
}

func NewCategoryHandler(categoryService service.CategoryService) *CategoryHandler {
	return &CategoryHandler{categoryService: categoryService}
}

func (h *CategoryHandler) ListCategories(c *gin.Context) {
	opts := resource.ListOptions{
		Page:     shared.ParseIntQuery(c, "page", 1),
		PageSize: shared.ParseIntQuery(c, "size", 100),
	}

	categories, err := h.categoryService.ListCategories(c.Request.Context(), opts)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	items := make([]interface{}, len(categories))
	for i, cat := range categories {
		items[i] = convertCategoryToHaloFormat(cat)
	}

	c.JSON(http.StatusOK, gin.H{
		"items": items,
		"total": len(categories),
	})
}

func (h *CategoryHandler) CreateCategory(c *gin.Context) {
	var req struct {
		APIVersion string `json:"apiVersion"`
		Kind       string `json:"kind"`
		Metadata   struct {
			Name         string `json:"name"`
			GenerateName string `json:"generateName"`
		} `json:"metadata"`
		Spec struct {
			DisplayName  string `json:"displayName"`
			Slug         string `json:"slug"`
			Description  string `json:"description"`
			Cover        string `json:"cover"`
			Template     string `json:"template"`
			Priority     int    `json:"priority"`
			ParentName   string `json:"parentName"`
			HideFromList bool   `json:"hideFromList"`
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

	category := content.NewCategory(name)
	category.Spec = content.CategorySpec{
		DisplayName:  req.Spec.DisplayName,
		Slug:         req.Spec.Slug,
		Description:  req.Spec.Description,
		Cover:        req.Spec.Cover,
		Template:     req.Spec.Template,
		Priority:     req.Spec.Priority,
		ParentName:   req.Spec.ParentName,
		HideFromList: req.Spec.HideFromList,
	}

	if err := h.categoryService.CreateCategory(c.Request.Context(), category); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, convertCategoryToHaloFormat(*category))
}

func (h *CategoryHandler) GetCategory(c *gin.Context) {
	name := c.Param("id")
	if name == "" {
		name = c.Param("name")
	}

	category, err := h.categoryService.GetCategory(c.Request.Context(), name)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "category not found"})
		return
	}

	c.JSON(http.StatusOK, convertCategoryToHaloFormat(*category))
}

func (h *CategoryHandler) UpdateCategory(c *gin.Context) {
	name := c.Param("id")
	if name == "" {
		name = c.Param("name")
	}

	category, err := h.categoryService.GetCategory(c.Request.Context(), name)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "category not found"})
		return
	}

	var req struct {
		Spec struct {
			DisplayName  string `json:"displayName"`
			Slug         string `json:"slug"`
			Description  string `json:"description"`
			Cover        string `json:"cover"`
			Template     string `json:"template"`
			Priority     int    `json:"priority"`
			ParentName   string `json:"parentName"`
			HideFromList bool   `json:"hideFromList"`
		} `json:"spec"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	category.Spec.DisplayName = req.Spec.DisplayName
	category.Spec.Slug = req.Spec.Slug
	category.Spec.Description = req.Spec.Description
	category.Spec.Cover = req.Spec.Cover
	category.Spec.Template = req.Spec.Template
	category.Spec.Priority = req.Spec.Priority
	category.Spec.ParentName = req.Spec.ParentName
	category.Spec.HideFromList = req.Spec.HideFromList

	if err := h.categoryService.UpdateCategory(c.Request.Context(), category); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, convertCategoryToHaloFormat(*category))
}

func (h *CategoryHandler) DeleteCategory(c *gin.Context) {
	name := c.Param("id")
	if name == "" {
		name = c.Param("name")
	}

	if err := h.categoryService.DeleteCategory(c.Request.Context(), name); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusNoContent, nil)
}

func convertCategoryToHaloFormat(cat content.Category) map[string]interface{} {
	return map[string]interface{}{
		"apiVersion": content.CategoryGroup + "/" + content.CategoryVersion,
		"kind":       content.CategoryKind,
		"metadata": map[string]interface{}{
			"name":              cat.Metadata.Name,
			"creationTimestamp": cat.Metadata.CreationTimestamp,
			"labels":            cat.Metadata.Labels,
		},
		"spec": map[string]interface{}{
			"displayName":  cat.Spec.DisplayName,
			"slug":         cat.Spec.Slug,
			"description":  cat.Spec.Description,
			"cover":        cat.Spec.Cover,
			"template":     cat.Spec.Template,
			"priority":     cat.Spec.Priority,
			"parentName":   cat.Spec.ParentName,
			"hideFromList": cat.Spec.HideFromList,
		},
		"status": cat.Status,
	}
}
