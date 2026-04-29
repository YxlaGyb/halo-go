package handlers

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"

	"openolah/internal/extension/content"
	"openolah/internal/extension/resource"
)

func ListCategories(c *gin.Context) {
	opts := resource.ListOptions{
		Page:     parseIntQuery(c, "page", 1),
		PageSize: parseIntQuery(c, "size", 100),
	}

	categories, err := listCategories(c.Request.Context(), opts)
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

func CreateCategory(c *gin.Context) {
	var req struct {
		APIVersion  string `json:"apiVersion"`
		Kind        string `json:"kind"`
		Metadata    struct {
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

	spec := content.CategorySpec{
		DisplayName:  req.Spec.DisplayName,
		Slug:         req.Spec.Slug,
		Description:  req.Spec.Description,
		Cover:        req.Spec.Cover,
		Template:     req.Spec.Template,
		Priority:     req.Spec.Priority,
		ParentName:   req.Spec.ParentName,
		HideFromList: req.Spec.HideFromList,
	}

	cat, err := createCategory(c.Request.Context(), name, spec)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, convertCategoryToHaloFormat(*cat))
}

func GetCategory(c *gin.Context) {
	name := c.Param("id")
	if name == "" {
		name = c.Param("name")
	}

	cat, err := getCategory(c.Request.Context(), name)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "category not found"})
		return
	}

	c.JSON(http.StatusOK, convertCategoryToHaloFormat(*cat))
}

func UpdateCategory(c *gin.Context) {
	name := c.Param("id")
	if name == "" {
		name = c.Param("name")
	}

	cat, err := getCategory(c.Request.Context(), name)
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

	cat.Spec.DisplayName = req.Spec.DisplayName
	cat.Spec.Slug = req.Spec.Slug
	cat.Spec.Description = req.Spec.Description
	cat.Spec.Cover = req.Spec.Cover
	cat.Spec.Template = req.Spec.Template
	cat.Spec.Priority = req.Spec.Priority
	cat.Spec.ParentName = req.Spec.ParentName
	cat.Spec.HideFromList = req.Spec.HideFromList

	if err := updateExtension(c.Request.Context(), cat); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, convertCategoryToHaloFormat(*cat))
}

func DeleteCategory(c *gin.Context) {
	name := c.Param("id")
	if name == "" {
		name = c.Param("name")
	}

	gvk := resource.GroupVersionKind{
		Group:   content.CategoryGroup,
		Version: content.CategoryVersion,
		Kind:    content.CategoryKind,
	}

	if err := deleteExtension(c.Request.Context(), name, gvk); err != nil {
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
