package console

import (
	"context"
	"net/http"

	"github.com/gin-gonic/gin"

	"openolah/internal/extension/resource"
	"openolah/internal/extension/settings"
	"openolah/internal/handler/shared"
)

func GetSetting(c *gin.Context) {
	name := c.Param("name")

	if name == "policy-setting-local" || name == "local-policy-template-setting" {
		c.JSON(http.StatusOK, gin.H{
			"apiVersion": "v1alpha1",
			"kind":       "Setting",
			"metadata": gin.H{
				"name": name,
			},
			"spec": gin.H{
				"forms": []gin.H{
					{
						"group": "default",
						"label": "Default",
						"formSchema": []gin.H{
							{
								"$formkit": "text",
								"name":     "location",
								"label":    "存储位置",
								"help":     "~/.halo2/attachments/upload 下的子目录",
							},
						},
					},
				},
			},
		})
		return
	}

	value, err := getSettingRecord(c.Request.Context(), name)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Setting not found"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"key":   name,
		"value": value,
	})
}

func ListSettings(c *gin.Context) {
	records, err := listSettingRecords(c.Request.Context())
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to fetch settings"})
		return
	}

	items := make([]gin.H, 0, len(records))
	for key, value := range records {
		items = append(items, gin.H{"key": key, "value": value})
	}

	c.JSON(http.StatusOK, items)
}

func SaveSetting(c *gin.Context) {
	var req struct {
		Key   string `json:"key"`
		Value string `json:"value"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if err := updateSettingRecord(c.Request.Context(), req.Key, req.Value); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to save setting"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"key": req.Key, "value": req.Value})
}

func SaveSettingsBatch(c *gin.Context) {
	var req []struct {
		Key   string `json:"key"`
		Value string `json:"value"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	for _, item := range req {
		updateSettingRecord(c.Request.Context(), item.Key, item.Value)
	}

	c.JSON(http.StatusOK, gin.H{"message": "Settings saved successfully"})
}

func DeleteSetting(c *gin.Context) {
	key := c.Param("key")

	if err := deleteSettingRecord(c.Request.Context(), key); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to delete setting"})
		return
	}

	c.Status(http.StatusNoContent)
}

func GetSEOSettings(c *gin.Context) {
	result := map[string]string{
		"title":       "",
		"description": "",
		"keywords":    "",
	}

	if val, err := getSettingRecord(c.Request.Context(), "site_title"); err == nil {
		result["title"] = val
	}
	if val, err := getSettingRecord(c.Request.Context(), "site_description"); err == nil {
		result["description"] = val
	}
	if val, err := getSettingRecord(c.Request.Context(), "site_keywords"); err == nil {
		result["keywords"] = val
	}

	c.JSON(http.StatusOK, result)
}

func SaveSEOSettings(c *gin.Context) {
	var req struct {
		Title       string `json:"title"`
		Description string `json:"description"`
		Keywords    string `json:"keywords"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	updateSettingRecord(c.Request.Context(), "site_title", req.Title)
	updateSettingRecord(c.Request.Context(), "site_description", req.Description)
	updateSettingRecord(c.Request.Context(), "site_keywords", req.Keywords)

	c.JSON(http.StatusOK, gin.H{"message": "SEO settings saved successfully"})
}

func listSettingRecords(ctx context.Context) (map[string]string, error) {
	opts := resource.ListOptions{PageSize: 1000}
	gvk := resource.GroupVersionKind{
		Group:   settings.ConfigMapGroup,
		Version: settings.ConfigMapVersion,
		Kind:    settings.ConfigMapKind,
	}

	exts, err := shared.ListExtensions(ctx, gvk, opts)
	if err != nil {
		return nil, err
	}

	result := make(map[string]string)
	for _, ext := range exts {
		if cm, ok := ext.(*settings.ConfigMap); ok {
			if cm.Data != nil {
				if val, ok := cm.Data["value"]; ok {
					result[cm.Metadata.Name] = val
				}
			}
		}
	}
	return result, nil
}

func getSettingRecord(ctx context.Context, name string) (string, error) {
	cm := settings.NewConfigMap(name)
	if err := shared.GetExtension(ctx, name, cm); err != nil {
		return "", err
	}
	if cm.Data == nil {
		return "", nil
	}
	return cm.Data["value"], nil
}

func updateSettingRecord(ctx context.Context, name string, value string) error {
	cm := settings.NewConfigMap(name)
	err := shared.GetExtension(ctx, name, cm)
	if err != nil {
		cm.Data = map[string]string{"value": value}
		return shared.CreateExtension(ctx, cm)
	}
	if cm.Data == nil {
		cm.Data = make(map[string]string)
	}
	cm.Data["value"] = value
	return shared.UpdateExtension(ctx, cm)
}

func deleteSettingRecord(ctx context.Context, name string) error {
	gvk := resource.GroupVersionKind{
		Group:   settings.ConfigMapGroup,
		Version: settings.ConfigMapVersion,
		Kind:    settings.ConfigMapKind,
	}
	return shared.DeleteExtension(ctx, name, gvk)
}
