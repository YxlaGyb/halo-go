package handlers

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"

	"openolah/internal/models"
)

type Setting struct {
	APIVersion string      `json:"apiVersion"`
	Kind       string      `json:"kind"`
	Metadata   SettingMeta `json:"metadata"`
	Spec       SettingSpec `json:"spec"`
}

type SettingMeta struct {
	Name string `json:"name"`
}

type SettingSpec struct {
	Forms []SettingForm `json:"forms"`
}

type SettingForm struct {
	Group     string            `json:"group"`
	Label     string            `json:"label"`
	FormSchema []FormSchemaItem `json:"formSchema"`
}

type FormSchemaItem map[string]interface{}

type Validation struct {
	Required bool   `json:"required,omitempty"`
	Message  string `json:"message,omitempty"`
}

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
							{
								"$formkit":             "text",
								"name":                 "maxFileSize",
								"label":                "最大单文件大小",
								"validation":           [][]string{{"matches", "/^(0|[1-9]\\d*)(?:[KMG]B)?$/"}},
								"validation-visibility": "live",
								"validation-messages": gin.H{
									"matches": "输入格式错误，遵循：整数 + 大写的单位（KB, MB, GB）",
								},
								"help": "0 表示不限制，示例：5KB、10MB、1GB",
							},
							{
								"$formkit": "checkbox",
								"name":     "allowedFileTypes",
								"label":    "文件类型限制",
								"help":     "限制允许上传的文件类型",
								"options": []gin.H{
									{"label": "无限制", "value": "ALL"},
									{"label": "图片", "value": "IMAGE"},
									{"label": "SVG", "value": "SVG"},
									{"label": "视频", "value": "VIDEO"},
									{"label": "音频", "value": "AUDIO"},
									{"label": "文档", "value": "DOCUMENT"},
									{"label": "压缩包", "value": "ARCHIVE"},
								},
							},
							{
								"$formkit": "checkbox",
								"name":     "alwaysRenameFilename",
								"id":       "alwaysRenameFilename",
								"label":    "是否总是重命名文件名",
								"help":     "勾选后上传后的文件名将被重命名",
								"value":    false,
							},
							{
								"$formkit": "group",
								"if":       "$get(alwaysRenameFilename).value",
								"id":       "renameStrategy",
								"name":     "renameStrategy",
								"label":    "重命名策略",
								"value": gin.H{
									"method":       "RANDOM",
									"randomLength": 32,
								},
								"children": []gin.H{
									{
										"$formkit": "radio",
										"name":     "method",
										"label":    "重命名方法",
										"options": []gin.H{
											{"label": "随机字符串", "value": "RANDOM"},
											{"label": "UUID", "value": "UUID"},
											{"label": "时间戳（毫秒级）", "value": "TIMESTAMP"},
										},
									},
									{
										"$formkit":             "number",
										"number":               "integer",
										"if":                   "$value.method === RANDOM",
										"name":                 "randomLength",
										"id":                   "randomLength",
										"label":                "随机文件名长度",
										"help":                 "默认值为 32。因为文件名的长度限制，随机文件名的长度范围为 [8, 64]。",
										"validation":           "between:8,64",
										"validation-visibility": "live",
										"min":                  8,
										"max":                  64,
									},
									{
										"$formkit": "checkbox",
										"name":     "excludeOriginalFilename",
										"label":    "是否排除原始文件名",
										"help":     "勾选后重命名后的文件名将不包含原始文件名",
									},
								},
							},
						},
					},
				},
			},
		})
		return
	}

	var setting models.Setting
	if err := db.Where("`key` = ?", name).First(&setting).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			c.JSON(http.StatusNotFound, gin.H{"error": "Setting not found"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to fetch setting"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"key":   setting.Key,
		"value": setting.Value,
	})
}

func ListSettings(c *gin.Context) {
	var settings []models.Setting
	if err := db.Find(&settings).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to fetch settings"})
		return
	}

	items := make([]gin.H, len(settings))
	for i, s := range settings {
		items[i] = gin.H{"key": s.Key, "value": s.Value}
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

	var setting models.Setting
	err := db.Where("`key` = ?", req.Key).First(&setting).Error
	if err == gorm.ErrRecordNotFound {
		setting = models.Setting{Key: req.Key, Value: req.Value}
		if err := db.Create(&setting).Error; err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to save setting"})
			return
		}
	} else if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to fetch setting"})
		return
	} else {
		setting.Value = req.Value
		if err := db.Save(&setting).Error; err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to save setting"})
			return
		}
	}

	c.JSON(http.StatusOK, gin.H{"key": setting.Key, "value": setting.Value})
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
		var setting models.Setting
		err := db.Where("`key` = ?", item.Key).First(&setting).Error
		if err == gorm.ErrRecordNotFound {
			setting = models.Setting{Key: item.Key, Value: item.Value}
			db.Create(&setting)
		} else if err == nil {
			setting.Value = item.Value
			db.Save(&setting)
		}
	}

	c.JSON(http.StatusOK, gin.H{"message": "Settings saved successfully"})
}

func DeleteSetting(c *gin.Context) {
	key := c.Param("key")

	if err := db.Where("`key` = ?", key).Delete(&models.Setting{}).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to delete setting"})
		return
	}

	c.Status(http.StatusNoContent)
}

func GetSEOSettings(c *gin.Context) {
	settings := map[string]string{
		"title":       "",
		"description": "",
		"keywords":    "",
	}

	var s models.Setting
	if err := db.Where("`key` = ?", "site_title").First(&s).Error; err == nil {
		settings["title"] = s.Value
	}
	if err := db.Where("`key` = ?", "site_description").First(&s).Error; err == nil {
		settings["description"] = s.Value
	}
	if err := db.Where("`key` = ?", "site_keywords").First(&s).Error; err == nil {
		settings["keywords"] = s.Value
	}

	c.JSON(http.StatusOK, settings)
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

	saveSetting := func(key, value string) {
		var setting models.Setting
		err := db.Where("`key` = ?", key).First(&setting).Error
		if err == gorm.ErrRecordNotFound {
			db.Create(&models.Setting{Key: key, Value: value})
		} else if err == nil {
			setting.Value = value
			db.Save(&setting)
		}
	}

	saveSetting("site_title", req.Title)
	saveSetting("site_description", req.Description)
	saveSetting("site_keywords", req.Keywords)

	c.JSON(http.StatusOK, gin.H{"message": "SEO settings saved successfully"})
}
