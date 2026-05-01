package router

import (
	"context"
	"encoding/json"
	"strconv"
)

func (tr *ThemeRouter) loadThemeConfig(ctx context.Context, site *SiteData) {
	configMapName := "theme-fuwari-json-config"
	cm := tr.getConfigMap(ctx, configMapName)
	if cm == nil {
		return
	}

	tr.parseBaseConfig(cm.Data, site)
	tr.parseStyleConfig(cm.Data, site)
	tr.parseProfileConfig(cm.Data, site)
	tr.parseSidebarConfig(cm.Data, site)
	tr.parsePostConfig(cm.Data, site)
}

func (tr *ThemeRouter) parseBaseConfig(data map[string]string, site *SiteData) {
	baseStr, ok := data["base"]
	if !ok || baseStr == "" {
		return
	}

	var baseConfig map[string]interface{}
	if err := json.Unmarshal([]byte(baseStr), &baseConfig); err != nil {
		return
	}

	tr.parseThemeColor(baseConfig, site)
	tr.parseBanner(baseConfig, site)
}

func (tr *ThemeRouter) parseThemeColor(baseConfig map[string]interface{}, site *SiteData) {
	themeColor, ok := baseConfig["themeColor"].(map[string]interface{})
	if !ok {
		return
	}

	if hue, ok := themeColor["hue"].(float64); ok {
		site.ThemeColorHue = int(hue)
	} else if hueStr, ok := themeColor["hue"].(string); ok {
		if hue, err := strconv.Atoi(hueStr); err == nil {
			site.ThemeColorHue = hue
		}
	}
	if fixed, ok := themeColor["fixed"].(bool); ok {
		site.ThemeColorFixed = fixed
	}
}

func (tr *ThemeRouter) parseBanner(baseConfig map[string]interface{}, site *SiteData) {
	banner, ok := baseConfig["banner"].(map[string]interface{})
	if !ok {
		return
	}

	if enable, ok := banner["enable"].(bool); ok {
		site.BannerEnable = enable
	}
	if src, ok := banner["src"].(string); ok {
		site.BannerSrc = src
	}
	if position, ok := banner["position"].(string); ok {
		site.BannerPosition = position
	}
	if credit, ok := banner["credit"].(map[string]interface{}); ok {
		if enable, ok := credit["enable"].(bool); ok {
			site.BannerCreditEnable = enable
		}
		if text, ok := credit["text"].(string); ok {
			site.BannerCreditText = text
		}
		if url, ok := credit["url"].(string); ok {
			site.BannerCreditUrl = url
		}
	}
}

func (tr *ThemeRouter) parseStyleConfig(data map[string]string, site *SiteData) {
	styleStr, ok := data["style"]
	if !ok || styleStr == "" {
		return
	}

	var styleConfig map[string]interface{}
	if err := json.Unmarshal([]byte(styleStr), &styleConfig); err != nil {
		return
	}

	if colorScheme, ok := styleConfig["color_scheme"].(string); ok {
		site.ColorScheme = colorScheme
	}
	if enableChange, ok := styleConfig["enable_change_color_scheme"].(bool); ok {
		site.EnableChangeColorScheme = enableChange
	}
}

func (tr *ThemeRouter) parseProfileConfig(data map[string]string, site *SiteData) {
	profileStr, ok := data["profile"]
	if !ok || profileStr == "" {
		return
	}

	var profileConfig map[string]interface{}
	if err := json.Unmarshal([]byte(profileStr), &profileConfig); err != nil {
		return
	}

	if enable, ok := profileConfig["enable_profile"].(bool); ok {
		site.ProfileEnable = enable
	}
	if autoName, ok := profileConfig["auto_name"].(bool); ok {
		site.ProfileAutoName = autoName
	}
	if autoBio, ok := profileConfig["auto_bio"].(bool); ok {
		site.ProfileAutoBio = autoBio
	}
	if autoAvatar, ok := profileConfig["auto_avatar"].(bool); ok {
		site.ProfileAutoAvatar = autoAvatar
	}
	if name, ok := profileConfig["name"].(string); ok {
		site.ProfileName = name
		site.AuthorName = name
	}
	if bio, ok := profileConfig["bio"].(string); ok {
		site.ProfileBio = bio
		site.AuthorBio = bio
	}
	if avatar, ok := profileConfig["avatar"].(string); ok {
		site.ProfileAvatar = avatar
		site.AuthorAvatar = avatar
	}
	if url, ok := profileConfig["url"].(string); ok {
		site.ProfileURL = url
		site.AuthorURL = url
	}
}

func (tr *ThemeRouter) parseSidebarConfig(data map[string]string, site *SiteData) {
	sidebarStr, ok := data["sidebar"]
	if !ok || sidebarStr == "" {
		return
	}

	var sidebarConfig map[string]interface{}
	if err := json.Unmarshal([]byte(sidebarStr), &sidebarConfig); err != nil {
		return
	}

	widgets, ok := sidebarConfig["widgets"].([]interface{})
	if !ok {
		return
	}

	for _, widget := range widgets {
		if widgetMap, ok := widget.(map[string]interface{}); ok {
			if value, ok := widgetMap["value"].(string); ok {
				site.SidebarWidgets = append(site.SidebarWidgets, SidebarWidget{
					Value: value,
				})
			}
		}
	}
}

func (tr *ThemeRouter) parsePostConfig(data map[string]string, site *SiteData) {
	postStr, ok := data["post"]
	if !ok || postStr == "" {
		return
	}

	var postConfig map[string]interface{}
	if err := json.Unmarshal([]byte(postStr), &postConfig); err != nil {
		return
	}

	if toc, ok := postConfig["toc"].(map[string]interface{}); ok {
		if enable, ok := toc["enable"].(bool); ok {
			site.TOCEnable = enable
		}
		if depth, ok := toc["max_depth"].(float64); ok {
			site.TOCDepth = int(depth)
		}
	}
}
