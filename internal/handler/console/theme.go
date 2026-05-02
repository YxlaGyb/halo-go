package console

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"

	settingsPkg "openolah/internal/extension/settings"
	"openolah/internal/handler/shared"
	"openolah/internal/theme"
)

func ListThemes(c *gin.Context) {
	manager := theme.GetThemeManager()
	if manager == nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "theme manager not initialized"})
		return
	}

	themes := manager.List()

	var result []gin.H
	for _, t := range themes {
		settingName := ""
		configMapName := ""
		if settingsYaml, _ := t.LoadSettingsYaml(); settingsYaml != nil {
			settingName = "theme-" + t.Metadata.Name + "-setting"
			configMapName = "theme-" + t.Metadata.Name + "-json-config"
		}

		result = append(result, gin.H{
			"apiVersion": "theme.halo.run/v1alpha1",
			"kind":       "Theme",
			"metadata": gin.H{
				"name":              t.Metadata.Name,
				"creationTimestamp": time.Now().Format(time.RFC3339),
			},
			"spec": gin.H{
				"displayName":   t.Metadata.Name,
				"version":       t.Metadata.Version,
				"description":   t.Metadata.Description,
				"logo":          t.Metadata.Preview,
				"author": gin.H{
					"name": t.Metadata.Author,
				},
				"requires":      ">=2.0.0",
				"settingName":   settingName,
				"configMapName": configMapName,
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

	settingName := ""
	configMapName := ""
	if settingsYaml, _ := t.LoadSettingsYaml(); settingsYaml != nil {
		settingName = "theme-" + t.Metadata.Name + "-setting"
		configMapName = "theme-" + t.Metadata.Name + "-json-config"
	}

	c.JSON(http.StatusOK, gin.H{
		"apiVersion": "theme.halo.run/v1alpha1",
		"kind":       "Theme",
		"metadata": gin.H{
			"name":              t.Metadata.Name,
			"creationTimestamp": time.Now().Format(time.RFC3339),
		},
		"spec": gin.H{
			"displayName":   t.Metadata.Name,
			"version":       t.Metadata.Version,
			"description":   t.Metadata.Description,
			"logo":          t.Metadata.Preview,
			"author": gin.H{
				"name": t.Metadata.Author,
			},
			"requires":      ">=2.0.0",
			"settingName":   settingName,
			"configMapName": configMapName,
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

	ctx := c.Request.Context()
	cm := settingsPkg.NewConfigMap("system-active-theme")
	cm.Data = map[string]string{"value": name}
	_ = shared.CreateExtension(ctx, cm)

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

	settingName := ""
	configMapName := ""
	if settingsYaml, _ := t.LoadSettingsYaml(); settingsYaml != nil {
		settingName = "theme-" + t.Metadata.Name + "-setting"
		configMapName = "theme-" + t.Metadata.Name + "-json-config"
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
			"configMapName": configMapName,
		},
	})
}

func ListThemeTemplates(c *gin.Context) {
	name := c.Param("name")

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

	if name == "-" {
		t := manager.GetActiveTheme()
		if t == nil {
			c.JSON(http.StatusNotFound, gin.H{"error": "no active theme found"})
			return
		}
		name = t.Metadata.Name
	}

	t, ok := manager.Get(name)
	if !ok {
		c.JSON(http.StatusNotFound, gin.H{"error": "theme not found"})
		return
	}

	settingsYaml, err := t.LoadSettingsYaml()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to load settings.yaml: " + err.Error()})
		return
	}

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

	c.JSON(http.StatusOK, settingsYaml)
}

func UpdateThemeSettings(c *gin.Context) {
	name := c.Param("name")

	var settingsData map[string]string
	if err := c.ShouldBindJSON(&settingsData); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	ctx := c.Request.Context()
	configMapName := "theme-" + name + "-settings"

	cm := settingsPkg.NewConfigMap(configMapName)
	err := shared.GetExtension(ctx, configMapName, cm)
	if err != nil {
		cm.Data = settingsData
		err = shared.CreateExtension(ctx, cm)
	} else {
		if cm.Data == nil {
			cm.Data = make(map[string]string)
		}
		for key, value := range settingsData {
			cm.Data[key] = value
		}
		err = shared.UpdateExtension(ctx, cm)
	}

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to save settings: " + err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "settings updated successfully"})
}

func InstallThemeFromUri(c *gin.Context) {
	var req struct {
		Uri string `json:"uri"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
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

func GetThemeJsonConfig(c *gin.Context) {
	name := c.Param("name")

	manager := theme.GetThemeManager()
	if manager == nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "theme manager not initialized"})
		return
	}

	if name == "-" {
		t := manager.GetActiveTheme()
		if t == nil {
			c.JSON(http.StatusNotFound, gin.H{"error": "no active theme found"})
			return
		}
		name = t.Metadata.Name
	}

	t, ok := manager.Get(name)
	if !ok {
		c.JSON(http.StatusNotFound, gin.H{"error": "theme not found"})
		return
	}

	ctx := c.Request.Context()
	configMapName := "theme-" + name + "-json-config"
	cm := settingsPkg.NewConfigMap(configMapName)

	err := shared.GetExtension(ctx, configMapName, cm)
	if err == nil && cm.Data != nil && len(cm.Data) > 0 {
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

	settingsYaml, err := t.LoadSettingsYaml()
	if err != nil || settingsYaml == nil {
		c.JSON(http.StatusOK, gin.H{})
		return
	}

	defaultConfig := buildDefaultConfigFromSettings(settingsYaml)
	c.JSON(http.StatusOK, defaultConfig)
}

func UpdateThemeJsonConfig(c *gin.Context) {
	name := c.Param("name")

	var config map[string]interface{}
	if err := c.ShouldBindJSON(&config); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	configMapName := "theme-" + name + "-json-config"
	data := make(map[string]string)
	for key, value := range config {
		if jsonBytes, err := json.Marshal(value); err == nil {
			data[key] = string(jsonBytes)
		} else {
			data[key] = fmt.Sprintf("%v", value)
		}
	}

	ctx := c.Request.Context()
	cm := settingsPkg.NewConfigMap(configMapName)
	err := shared.GetExtension(ctx, configMapName, cm)
	if err != nil {
		cm.Data = data
		err = shared.CreateExtension(ctx, cm)
	} else {
		if cm.Data == nil {
			cm.Data = make(map[string]string)
		}
		for key, value := range data {
			cm.Data[key] = value
		}
		err = shared.UpdateExtension(ctx, cm)
	}

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to save config: " + err.Error()})
		return
	}

	c.Status(http.StatusNoContent)
}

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

func extractDefaultValues(schemaItem interface{}, result map[string]interface{}) {
	schema, ok := schemaItem.(map[string]interface{})
	if !ok {
		return
	}

	name, hasName := schema["name"].(string)
	if !hasName || name == "" {
		return
	}

	children, hasChildren := schema["children"].([]interface{})
	if hasChildren {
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

	if value, hasValue := schema["value"]; hasValue {
		result[name] = value
	}
}

func getThemeSettingsFromConfigMap(ctx context.Context, themeName string) (map[string]string, error) {
	configMapName := "theme-" + themeName + "-settings"
	cm := settingsPkg.NewConfigMap(configMapName)
	if err := shared.GetExtension(ctx, configMapName, cm); err != nil {
		return nil, err
	}
	if cm.Data == nil {
		return make(map[string]string), nil
	}
	return cm.Data, nil
}

func saveThemeSettingsToConfigMap(ctx context.Context, themeName string, settingsData map[string]string) error {
	configMapName := "theme-" + themeName + "-settings"

	cm := settingsPkg.NewConfigMap(configMapName)
	err := shared.GetExtension(ctx, configMapName, cm)
	if err != nil {
		cm.Data = settingsData
		return shared.CreateExtension(ctx, cm)
	}

	if cm.Data == nil {
		cm.Data = make(map[string]string)
	}
	for key, value := range settingsData {
		cm.Data[key] = value
	}
	return shared.UpdateExtension(ctx, cm)
}
