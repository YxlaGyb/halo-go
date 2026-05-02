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

	// Return full system setting definition for "system" setting
	if name == "system" {
		c.JSON(http.StatusOK, getSystemSetting())
		return
	}

	value, err := getSettingRecord(c.Request.Context(), name)
	if err != nil {
		// Return empty setting instead of 404 for compatibility
		c.JSON(http.StatusOK, gin.H{
			"apiVersion": "v1alpha1",
			"kind":       "Setting",
			"metadata": gin.H{
				"name": name,
			},
			"spec": gin.H{
				"forms": []gin.H{},
			},
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"key":   name,
		"value": value,
	})
}

// getSystemSetting returns the full system setting definition matching Halo's structure
func getSystemSetting() gin.H {
	return gin.H{
		"apiVersion": "v1alpha1",
		"kind":       "Setting",
		"metadata": gin.H{
			"name": "system",
		},
		"spec": gin.H{
			"forms": []gin.H{
				{
					"group": "basic",
					"label": "基本设置",
					"formSchema": []gin.H{
						{"$formkit": "text", "label": "站点标题", "name": "title", "validation": "required"},
						{"$formkit": "text", "label": "站点副标题", "name": "subtitle"},
						{"$formkit": "attachment", "label": "Logo", "name": "logo", "width": "4rem", "accepts": []string{"image/*"}},
						{"$formkit": "attachment", "label": "Favicon", "name": "favicon", "width": "4rem", "accepts": []string{"image/*"}},
						{"$formkit": "select", "label": "首选语言", "name": "language", "value": "zh-CN", "options": []gin.H{
							{"label": "English", "value": "en"},
							{"label": "简体中文", "value": "zh-CN"},
						}},
					},
				},
				{
					"group": "post",
					"label": "文章设置",
					"formSchema": []gin.H{
						{"$formkit": "number", "label": "文章列表显示条数", "name": "postPageSize", "value": 10, "min": 1, "max": 100},
						{"$formkit": "number", "label": "归档页文章显示条数", "name": "archivePageSize", "value": 10, "min": 1, "max": 100},
						{"$formkit": "number", "label": "分类页文章显示条数", "name": "categoryPageSize", "value": 10, "min": 1, "max": 100},
						{"$formkit": "number", "label": "标签页文章显示条数", "name": "tagPageSize", "value": 10, "min": 1, "max": 100},
						{"$formkit": "select", "label": "别名生成策略", "name": "slugGenerationStrategy", "value": "generateByTitle", "options": []gin.H{
							{"label": "根据标题", "value": "generateByTitle"},
							{"label": "时间戳", "value": "timestamp"},
							{"label": "Short UUID", "value": "shortUUID"},
						}},
					},
				},
				{
					"group": "seo",
					"label": "SEO 设置",
					"formSchema": []gin.H{
						{"$formkit": "checkbox", "name": "blockSpiders", "label": "屏蔽搜索引擎", "value": false},
						{"$formkit": "textarea", "name": "keywords", "label": "站点关键词", "auto-height": true},
						{"$formkit": "textarea", "name": "description", "label": "站点描述", "auto-height": true},
					},
				},
				{
					"group": "user",
					"label": "用户设置",
					"formSchema": []gin.H{
						{"$formkit": "checkbox", "name": "allowRegistration", "id": "allowRegistration", "key": "allowRegistration", "label": "开放注册", "value": false},
						{"$formkit": "checkbox", "name": "mustVerifyEmailOnRegistration", "label": "注册需验证邮箱", "value": false},
						{"$formkit": "textarea", "name": "protectedUsernames", "label": "保留用户名与名称", "value": "admin,administrator,root,system"},
					},
				},
				{
					"group": "comment",
					"label": "评论设置",
					"formSchema": []gin.H{
						{"$formkit": "checkbox", "name": "enable", "value": true, "label": "启用评论"},
						{"$formkit": "checkbox", "name": "requireReviewForNew", "value": true, "label": "新评论审核"},
						{"$formkit": "checkbox", "name": "systemUserOnly", "value": false, "label": "仅允许注册用户评论"},
					},
				},
				{
					"group": "routeRules",
					"label": "主题路由设置",
					"formSchema": []gin.H{
						{"$formkit": "checkbox", "label": "关闭主题预览", "name": "disableThemePreview", "value": false},
						{"$formkit": "text", "label": "分类页路由前缀", "value": "categories", "name": "categories"},
						{"$formkit": "text", "label": "标签页路由前缀", "value": "tags", "name": "tags"},
						{"$formkit": "text", "label": "归档页路由前缀", "value": "archives", "name": "archives"},
						{"$formkit": "select", "label": "文章详情页访问规则", "value": "/archives/{slug}", "name": "post", "options": []gin.H{
							{"label": "/archives/{slug}", "value": "/archives/{slug}"},
							{"label": "/archives/{name}", "value": "/archives/{name}"},
							{"label": "/{year}/{slug}", "value": "/{year:\\d{4}}/{slug}"},
						}},
					},
				},
				{
					"group": "codeInjection",
					"label": "代码注入",
					"formSchema": []gin.H{
						{"$formkit": "code", "language": "html", "height": "200px", "label": "全局 head 标签", "name": "globalHead"},
						{"$formkit": "code", "language": "html", "height": "200px", "label": "内容页 head 标签", "name": "contentHead"},
						{"$formkit": "code", "language": "html", "height": "200px", "label": "页脚", "name": "footer"},
					},
				},
			},
		},
	}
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
