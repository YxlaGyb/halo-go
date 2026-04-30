package handlers

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"openolah/internal/extension/core"
	"openolah/internal/extension/resource"
)

func ListMenus(c *gin.Context) {
	opts := resource.ListOptions{
		Page:     parseIntQuery(c, "page", 1),
		PageSize: parseIntQuery(c, "size", 100),
	}

	menus, err := listMenus(c.Request.Context(), opts)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	if len(menus) == 0 {
		defaultMenu := core.NewMenu("main-menu")
		defaultMenu.Spec = core.MenuSpec{
			DisplayName: "主菜单",
		}
		if _, err := createMenu(c.Request.Context(), "main-menu", defaultMenu.Spec); err == nil {
			menus, _ = listMenus(c.Request.Context(), opts)
		}
	}

	items := make([]interface{}, len(menus))
	for i, menu := range menus {
		items[i] = convertMenuToHaloFormat(menu)
	}

	c.JSON(http.StatusOK, gin.H{
		"items":   items,
		"hasNext": false,
	})
}

func CreateMenu(c *gin.Context) {
	var req struct {
		APIVersion string `json:"apiVersion"`
		Kind       string `json:"kind"`
		Metadata   struct {
			Name string `json:"name"`
		} `json:"metadata"`
		Spec struct {
			DisplayName string         `json:"displayName"`
			MenuItems   []core.MenuItem `json:"menuItems"`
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

	spec := core.MenuSpec{
		DisplayName: req.Spec.DisplayName,
		MenuItems:   req.Spec.MenuItems,
	}

	menu, err := createMenu(c.Request.Context(), name, spec)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, convertMenuToHaloFormat(*menu))
}

func GetMenu(c *gin.Context) {
	name := c.Param("id")
	if name == "" {
		name = c.Param("name")
	}

	menu, err := getMenu(c.Request.Context(), name)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "menu not found"})
		return
	}

	c.JSON(http.StatusOK, convertMenuToHaloFormat(*menu))
}

func UpdateMenu(c *gin.Context) {
	name := c.Param("id")
	if name == "" {
		name = c.Param("name")
	}

	menu, err := getMenu(c.Request.Context(), name)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "menu not found"})
		return
	}

	var req struct {
		Spec struct {
			DisplayName string         `json:"displayName"`
			MenuItems   []core.MenuItem `json:"menuItems"`
		} `json:"spec"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	menu.Spec.DisplayName = req.Spec.DisplayName
	menu.Spec.MenuItems = req.Spec.MenuItems

	if err := updateExtension(c.Request.Context(), menu); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, convertMenuToHaloFormat(*menu))
}

func DeleteMenu(c *gin.Context) {
	name := c.Param("id")
	if name == "" {
		name = c.Param("name")
	}

	gvk := resource.GroupVersionKind{
		Group:   core.MenuGroup,
		Version: core.MenuVersion,
		Kind:    core.MenuKind,
	}

	if err := deleteExtension(c.Request.Context(), name, gvk); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusNoContent, nil)
}

func ListMenuItems(c *gin.Context) {
	name := c.Param("id")
	if name == "" {
		name = c.Param("name")
	}

	menu, err := getMenu(c.Request.Context(), name)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "menu not found"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"items":   menu.Spec.MenuItems,
		"hasNext": false,
	})
}

func CreateMenuItem(c *gin.Context) {
	name := c.Param("id")
	if name == "" {
		name = c.Param("name")
	}

	menu, err := getMenu(c.Request.Context(), name)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "menu not found"})
		return
	}

	var item core.MenuItem
	if err := c.ShouldBindJSON(&item); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	menu.Spec.MenuItems = append(menu.Spec.MenuItems, item)

	if err := updateExtension(c.Request.Context(), menu); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, item)
}

func UpdateMenuItem(c *gin.Context) {
	name := c.Param("id")
	if name == "" {
		name = c.Param("name")
	}

	itemName := c.Param("itemId")

	menu, err := getMenu(c.Request.Context(), name)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "menu not found"})
		return
	}

	var updateData core.MenuItem
	if err := c.ShouldBindJSON(&updateData); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	for i, item := range menu.Spec.MenuItems {
		if item.Name == itemName {
			menu.Spec.MenuItems[i] = updateData
			break
		}
	}

	if err := updateExtension(c.Request.Context(), menu); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, updateData)
}

func DeleteMenuItem(c *gin.Context) {
	name := c.Param("id")
	if name == "" {
		name = c.Param("name")
	}

	itemName := c.Param("itemId")

	menu, err := getMenu(c.Request.Context(), name)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "menu not found"})
		return
	}

	for i, item := range menu.Spec.MenuItems {
		if item.Name == itemName {
			menu.Spec.MenuItems = append(menu.Spec.MenuItems[:i], menu.Spec.MenuItems[i+1:]...)
			break
		}
	}

	if err := updateExtension(c.Request.Context(), menu); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusNoContent, nil)
}

func convertMenuToHaloFormat(menu core.Menu) map[string]interface{} {
	return map[string]interface{}{
		"apiVersion": core.MenuGroup + "/" + core.MenuVersion,
		"kind":       core.MenuKind,
		"metadata": map[string]interface{}{
			"name":              menu.Metadata.Name,
			"creationTimestamp": menu.Metadata.CreationTimestamp,
			"labels":            menu.Metadata.Labels,
		},
		"spec": map[string]interface{}{
			"displayName": menu.Spec.DisplayName,
			"menuItems":   menu.Spec.MenuItems,
		},
	}
}
