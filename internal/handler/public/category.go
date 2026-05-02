package public

import (
	"net/http"

	"github.com/gin-gonic/gin"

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
		PageSize: shared.ParseIntQuery(c, "size", 20),
	}

	categories, err := h.categoryService.ListCategories(c.Request.Context(), opts)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	items := make([]interface{}, len(categories))
	for i, cat := range categories {
		items[i] = map[string]interface{}{
			"apiVersion": content.CategoryGroup + "/" + content.CategoryVersion,
			"kind":       content.CategoryKind,
			"metadata": map[string]interface{}{
				"name":              cat.Metadata.Name,
				"creationTimestamp": cat.Metadata.CreationTimestamp,
			},
			"spec": map[string]interface{}{
				"displayName": cat.Spec.DisplayName,
				"slug":        cat.Spec.Slug,
				"description": cat.Spec.Description,
				"cover":       cat.Spec.Cover,
				"priority":    cat.Spec.Priority,
			},
		}
	}

	c.JSON(http.StatusOK, gin.H{
		"items": items,
		"total": len(items),
	})
}
