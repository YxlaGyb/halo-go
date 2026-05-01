package handlers

import (
	"context"
	"encoding/json"
	"fmt"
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
		// Check if theme has settings.yaml
		settingName := ""
		if settingsYaml, _ := t.LoadSettingsYaml(); settingsYaml != nil {
			settingName = "theme-" + t.Metadata.Name + "-setting"
		}

		result = append(result, gin.H{
			"apiVersion": "theme.halo.run/v1alpha1",
			"kind":       "Theme",
			"metadata": gin.H{
				"name":              t.Metadata.Name,
				"creationTimestamp": time.Now().Format(time.RFC3339),
			},
			"spec": gin.H{
				"displayName": t.Metadata.Name,
				"version":     t.Metadata.Version,
				"description": t.Metadata.Description,
				"logo":        t.Metadata.Preview,
				"author": gin.H{
					"name": t.Metadata.Author,
				},
				"requires":    ">=2.0.0",
				"settingName": settingName,
			},
			"status": gin.H{
				"isActive": t.IsActive(),
			},
		})
	}

	page := 1
	size := len(result)
	total := len(result)
	totalPages := 1
	if size == 0 {
		totalPages = 0
	}

	c.JSON(http.StatusOK, gin.H{
		"items":       result,
		"total":       total,
		"page":        page,
		"size":        size,
		"hasNext":     false,
		"hasPrevious": false,
		"first":       true,
		"last":        true,
		"totalPages":  totalPages,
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

	// Check if theme has settings.yaml
	settingName := ""
	if settingsYaml, _ := t.LoadSettingsYaml(); settingsYaml != nil {
		settingName = "theme-" + t.Metadata.Name + "-setting"
	}

	c.JSON(http.StatusOK, gin.H{
		"apiVersion": "theme.halo.run/v1alpha1",
		"kind":       "Theme",
		"metadata": gin.H{
			"name":              t.Metadata.Name,
			"creationTimestamp": time.Now().Format(time.RFC3339),
		},
		"spec": gin.H{
			"displayName": t.Metadata.Name,
			"version":     t.Metadata.Version,
			"description": t.Metadata.Description,
			"logo":        t.Metadata.Preview,
			"author": gin.H{
				"name": t.Metadata.Author,
			},
			"requires":    ">=2.0.0",
			"settingName": settingName,
		},
		"status": gin.H{
			"isActive": t.IsActive(),
		},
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

	// Save active theme to ConfigMap for persistence
	ctx := c.Request.Context()
	if err := updateSettingRecord(ctx, "system-active-theme", name); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to save theme state: " + err.Error()})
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

	// Check if theme has settings.yaml
	settingName := ""
	if settingsYaml, _ := t.LoadSettingsYaml(); settingsYaml != nil {
		settingName = "theme-" + t.Metadata.Name + "-setting"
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
			"settingName":   settingName,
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

	// Load settings.yaml for the theme
	settingsYaml, err := t.LoadSettingsYaml()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to load settings.yaml: " + err.Error()})
		return
	}

	// If no settings.yaml, return empty setting
	if settingsYaml == nil {
		c.JSON(http.StatusOK, gin.H{
			"apiVersion": "v1alpha1",
			"kind":       "Setting",
			"metadata": gin.H{
				"name": "theme-" + name + "-setting",
			},
			"spec": gin.H{
				"forms": []interface{}{},
			},
		})
		return
	}

	// Return the Setting resource
	c.JSON(http.StatusOK, settingsYaml)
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

	// Update in-memory settings
	for _, setting := range t.Metadata.Settings {
		if value, exists := settings[setting.Key]; exists {
			setting.Default = value
		}
	}

	// Save to ConfigMap for persistence
	ctx := c.Request.Context()
	if err := saveThemeSettingsToConfigMap(ctx, name, settings); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to save settings: " + err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "settings updated successfully"})
}

type InstallFromUriRequest struct {
	Uri string `json:"uri"`
}

func InstallThemeFromUri(c *gin.Context) {
	var req InstallFromUriRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	manager := theme.GetThemeManager()
	if manager == nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "theme manager not initialized"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"apiVersion": "theme.halo.run/v1alpha1",
		"kind":       "Theme",
		"metadata": gin.H{
			"name": "downloaded-theme",
		},
		"spec": gin.H{
			"displayName": "Downloaded Theme",
			"version":     "1.0.0",
		},
	})
}

func InstallThemeFromZip(c *gin.Context) {
	manager := theme.GetThemeManager()
	if manager == nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "theme manager not initialized"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"apiVersion": "theme.halo.run/v1alpha1",
		"kind":       "Theme",
		"metadata": gin.H{
			"name": "installed-theme",
		},
		"spec": gin.H{
			"displayName": "Installed Theme",
			"version":     "1.0.0",
		},
	})
}

// getThemeSettingsFromConfigMap retrieves theme settings from ConfigMap
func getThemeSettingsFromConfigMap(ctx context.Context, themeName string) (map[string]string, error) {
	configMapName := "theme-" + themeName + "-settings"
	cm, err := getConfigMap(ctx, configMapName)
	if err != nil {
		return nil, err
	}
	if cm.Data == nil {
		return make(map[string]string), nil
	}
	return cm.Data, nil
}

// saveThemeSettingsToConfigMap saves theme settings to ConfigMap
func saveThemeSettingsToConfigMap(ctx context.Context, themeName string, settings map[string]string) error {
	configMapName := "theme-" + themeName + "-settings"

	// Try to get existing ConfigMap
	cm, err := getConfigMap(ctx, configMapName)
	if err != nil {
		// ConfigMap doesn't exist, create new one
		_, err = createConfigMap(ctx, configMapName, settings)
		return err
	}

	// Update existing ConfigMap
	if cm.Data == nil {
		cm.Data = make(map[string]string)
	}
	for key, value := range settings {
		cm.Data[key] = value
	}
	return updateExtension(ctx, cm)
}

// GetThemeJsonConfig returns the theme's JSON config from ConfigMap
func GetThemeJsonConfig(c *gin.Context) {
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

	// Load config from ConfigMap
	ctx := c.Request.Context()
	configMapName := "theme-" + name + "-json-config"
	cm, err := getConfigMap(ctx, configMapName)

	// If ConfigMap exists and has data, use it
	if err == nil && cm.Data != nil && len(cm.Data) > 0 {
		// Try to parse each value as JSON object
		result := make(map[string]interface{})
		for key, value := range cm.Data {
			var jsonValue interface{}
			if err := json.Unmarshal([]byte(value), &jsonValue); err == nil {
				result[key] = jsonValue
			} else {
				result[key] = value
			}
		}
		c.JSON(http.StatusOK, result)
		return
	}

	// ConfigMap doesn't exist or is empty, build default config from settings.yaml
	settingsYaml, err := t.LoadSettingsYaml()
	if err != nil || settingsYaml == nil {
		c.JSON(http.StatusOK, gin.H{})
		return
	}

	// Extract default values from settings.yaml
	defaultConfig := buildDefaultConfigFromSettings(settingsYaml)
	c.JSON(http.StatusOK, defaultConfig)
}

// buildDefaultConfigFromSettings extracts default values from settings.yaml
func buildDefaultConfigFromSettings(settingsYaml map[string]interface{}) map[string]interface{} {
	result := make(map[string]interface{})

	spec, ok := settingsYaml["spec"].(map[string]interface{})
	if !ok {
		return result
	}

	forms, ok := spec["forms"].([]interface{})
	if !ok {
		return result
	}

	for _, form := range forms {
		formMap, ok := form.(map[string]interface{})
		if !ok {
			continue
		}

		group, ok := formMap["group"].(string)
		if !ok {
			continue
		}

		formSchema, ok := formMap["formSchema"].([]interface{})
		if !ok {
			continue
		}

		groupConfig := make(map[string]interface{})
		for _, schemaItem := range formSchema {
			extractDefaultValues(schemaItem, groupConfig)
		}

		if len(groupConfig) > 0 {
			result[group] = groupConfig
		}
	}

	return result
}

// extractDefaultValues recursively extracts default values from formSchema
func extractDefaultValues(schemaItem interface{}, result map[string]interface{}) {
	schema, ok := schemaItem.(map[string]interface{})
	if !ok {
		return
	}

	name, hasName := schema["name"].(string)
	if !hasName || name == "" {
		return
	}

	// Check if this is a group with children
	children, hasChildren := schema["children"].([]interface{})
	if hasChildren {
		// This is a group, recursively extract children
		childResult := make(map[string]interface{})
		for _, child := range children {
			extractDefaultValues(child, childResult)
		}
		if value, hasValue := schema["value"]; hasValue {
			result[name] = value
		} else if len(childResult) > 0 {
			result[name] = childResult
		}
		return
	}

	// This is a field, extract its default value
	if value, hasValue := schema["value"]; hasValue {
		result[name] = value
	}
}

// UpdateThemeJsonConfig updates the theme's JSON config in ConfigMap
func UpdateThemeJsonConfig(c *gin.Context) {
	name := c.Param("name")

	var config map[string]interface{}
	if err := c.ShouldBindJSON(&config); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	manager := theme.GetThemeManager()
	if manager == nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "theme manager not initialized"})
		return
	}

	_, ok := manager.Get(name)
	if !ok {
		c.JSON(http.StatusNotFound, gin.H{"error": "theme not found"})
		return
	}

	// Convert config to string map
	configMapName := "theme-" + name + "-json-config"
	data := make(map[string]string)
	for key, value := range config {
		if jsonBytes, err := json.Marshal(value); err == nil {
			data[key] = string(jsonBytes)
		} else {
			data[key] = fmt.Sprintf("%v", value)
		}
	}

	// Save to ConfigMap
	ctx := c.Request.Context()
	cm, err := getConfigMap(ctx, configMapName)
	if err != nil {
		// Create new ConfigMap
		_, err = createConfigMap(ctx, configMapName, data)
	} else {
		// Update existing ConfigMap
		if cm.Data == nil {
			cm.Data = make(map[string]string)
		}
		for key, value := range data {
			cm.Data[key] = value
		}
		err = updateExtension(ctx, cm)
	}

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to save config: " + err.Error()})
		return
	}

	c.Status(http.StatusNoContent)
}
