package handlers

import (
	"net/http"
	"time"

	"openolah/internal/theme"

	"github.com/gin-gonic/gin"
)

type ThemeHandler struct {
	themeManager   *theme.ThemeManager
	templateEngine *theme.TemplateEngine
	resourceCache  *theme.ResourceCache
}

func NewThemeHandler(tm *theme.ThemeManager, te *theme.TemplateEngine, rc *theme.ResourceCache) *ThemeHandler {
	return &ThemeHandler{
		themeManager:   tm,
		templateEngine: te,
		resourceCache:  rc,
	}
}

func ListThemes(c *gin.Context) {
	manager := theme.GetThemeManager()
	if manager == nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "theme manager not initialized"})
		return
	}

	themes := manager.List()

	var result []gin.H
	for _, t := range themes {
		result = append(result, gin.H{
			"name":        t.Metadata.Name,
			"version":     t.Metadata.Version,
			"description": t.Metadata.Description,
			"author":      t.Metadata.Author,
			"preview":     t.Metadata.Preview,
			"active":      t.IsActive(),
		})
	}

	c.JSON(http.StatusOK, gin.H{
		"items": result,
		"total": len(result),
	})
}

func GetTheme(c *gin.Context) {
	name := c.Param("name")

	manager := theme.GetThemeManager()
	if manager == nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "theme manager not initialized"})
		return
	}

	t, ok := manager.Get(name)
	if !ok {
		c.JSON(http.StatusNotFound, gin.H{"error": "theme not found"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"name":         t.Metadata.Name,
		"version":      t.Metadata.Version,
		"description":  t.Metadata.Description,
		"author":       t.Metadata.Author,
		"preview":      t.Metadata.Preview,
		"active":       t.IsActive(),
		"settings":     t.Metadata.Settings,
		"install_path": t.InstallPath,
	})
}

func InstallTheme(c *gin.Context) {
	name := c.Param("name")

	manager := theme.GetThemeManager()
	if manager == nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "theme manager not initialized"})
		return
	}

	loader := theme.NewThemeLoader(manager.GetThemeDir(), manager)
	t, err := loader.Install(name)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"name":        t.Metadata.Name,
		"version":     t.Metadata.Version,
		"description": t.Metadata.Description,
		"author":      t.Metadata.Author,
		"message":     "theme installed successfully",
	})
}

func UninstallTheme(c *gin.Context) {
	name := c.Param("name")

	manager := theme.GetThemeManager()
	if manager == nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "theme manager not initialized"})
		return
	}

	loader := theme.NewThemeLoader(manager.GetThemeDir(), manager)
	if err := loader.Uninstall(name); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	te := theme.GetTemplateEngine()
	if te != nil {
		te.DeleteCache(name)
	}

	c.JSON(http.StatusOK, gin.H{"message": "theme uninstalled successfully"})
}

func ActivateTheme(c *gin.Context) {
	name := c.Param("name")

	manager := theme.GetThemeManager()
	if manager == nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "theme manager not initialized"})
		return
	}

	if err := manager.SetActiveTheme(name); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	te := theme.GetTemplateEngine()
	if te != nil {
		te.ReloadTheme(name)
	}

	rc := theme.GetResourceCache()
	if rc != nil {
		rc.PreloadTheme(name)
	}

	c.JSON(http.StatusOK, gin.H{"message": "theme activated successfully", "active_theme": name})
}

func GetActiveTheme(c *gin.Context) {
	manager := theme.GetThemeManager()
	if manager == nil {
		c.JSON(http.StatusOK, gin.H{
			"apiVersion": "v1alpha1",
			"kind":       "Theme",
			"metadata": gin.H{
				"name": "default",
			},
			"spec": gin.H{
				"displayName": "Default Theme",
				"version":     "1.0.0",
			},
		})
		return
	}

	t := manager.GetActiveTheme()
	if t == nil {
		c.JSON(http.StatusOK, gin.H{
			"apiVersion": "v1alpha1",
			"kind":       "Theme",
			"metadata": gin.H{
				"name": "default",
			},
			"spec": gin.H{
				"displayName": "Default Theme",
				"version":     "1.0.0",
			},
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"apiVersion": "v1alpha1",
		"kind":       "Theme",
		"metadata": gin.H{
			"name":              t.Metadata.Name,
			"creationTimestamp": time.Now().Format(time.RFC3339),
		},
		"spec": gin.H{
			"displayName":   t.Metadata.Name,
			"version":       t.Metadata.Version,
			"author":        t.Metadata.Author,
			"description":   t.Metadata.Description,
			"logo":          t.Metadata.Preview,
			"website":       "",
			"repo":          "",
			"requires":      ">=2.0.0",
			"settingName":   "",
			"configMapName": "",
		},
	})
}

func ListThemeTemplates(c *gin.Context) {
	name := c.Param("name")

	manager := theme.GetThemeManager()
	if manager == nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "theme manager not initialized"})
		return
	}

	te := theme.GetTemplateEngine()
	if te == nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "template engine not initialized"})
		return
	}

	templates, err := te.ListTemplates(name)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"items": templates,
		"total": len(templates),
	})
}

func GetThemeSettings(c *gin.Context) {
	name := c.Param("name")

	manager := theme.GetThemeManager()
	if manager == nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "theme manager not initialized"})
		return
	}

	t, ok := manager.Get(name)
	if !ok {
		c.JSON(http.StatusNotFound, gin.H{"error": "theme not found"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"settings": t.Metadata.Settings,
	})
}

func UpdateThemeSettings(c *gin.Context) {
	name := c.Param("name")

	var settings map[string]string
	if err := c.ShouldBindJSON(&settings); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	manager := theme.GetThemeManager()
	if manager == nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "theme manager not initialized"})
		return
	}

	t, ok := manager.Get(name)
	if !ok {
		c.JSON(http.StatusNotFound, gin.H{"error": "theme not found"})
		return
	}

	for _, setting := range t.Metadata.Settings {
		if value, exists := settings[setting.Key]; exists {
			setting.Default = value
		}
	}

	c.JSON(http.StatusOK, gin.H{"message": "settings updated successfully"})
}
