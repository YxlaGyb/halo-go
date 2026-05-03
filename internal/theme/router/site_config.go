package router

import (
	"context"
	"encoding/json"

	"openolah/internal/extension/settings"
)

func (tr *ThemeRouter) getConfigMap(ctx context.Context, name string) *settings.ConfigMap {
	cm := settings.NewConfigMap(name)
	if err := tr.client.Get(ctx, name, cm); err != nil || cm.Data == nil {
		return nil
	}
	return cm
}

func (tr *ThemeRouter) loadSiteInfoConfig(ctx context.Context, site *SiteData) {
	cm := tr.getConfigMap(ctx, "system")
	if cm == nil {
		return
	}

	basicJson, ok := cm.Data["basic"]
	if !ok || basicJson == "" {
		return
	}

	var basicData map[string]interface{}
	if err := json.Unmarshal([]byte(basicJson), &basicData); err != nil {
		return
	}

	if title, ok := basicData["title"].(string); ok {
		site.Title = title
	}
	if subtitle, ok := basicData["subtitle"].(string); ok {
		site.Subtitle = subtitle
	}
	if logo, ok := basicData["logo"].(string); ok {
		site.Logo = logo
	}
	if url, ok := basicData["externalUrl"].(string); ok {
		site.URL = url
	}
}

func (tr *ThemeRouter) loadMenuConfig(ctx context.Context, site *SiteData) {
	cm := tr.getConfigMap(ctx, "menu-primary")
	if cm == nil {
		return
	}

	menuItemsStr, ok := cm.Data["menuItems"]
	if !ok || menuItemsStr == "" {
		return
	}

	var menuItems []map[string]interface{}
	if err := json.Unmarshal([]byte(menuItemsStr), &menuItems); err != nil {
		return
	}

	for _, item := range menuItems {
		name := ""
		url := ""
		icon := ""
		external := false
		if n, ok := item["name"].(string); ok {
			name = n
		}
		if u, ok := item["url"].(string); ok {
			url = u
		}
		if i, ok := item["icon"].(string); ok {
			icon = i
		}
		if e, ok := item["external"].(bool); ok {
			external = e
		}
		site.NavLinks = append(site.NavLinks, NavLink{
			Name:     name,
			Url:      url,
			Icon:     icon,
			External: external,
		})
	}
}

func (tr *ThemeRouter) loadBeianConfig(ctx context.Context, site *SiteData) {
	cm := tr.getConfigMap(ctx, "beian-config")
	if cm == nil {
		return
	}

	if icp, ok := cm.Data["icp_text"]; ok {
		site.ICP = icp
	}
	if icpLink, ok := cm.Data["icp_link"]; ok {
		site.ICPLink = icpLink
	}
	if gongan, ok := cm.Data["gongan_text"]; ok {
		site.GonganBeian = gongan
	}
	if gonganLink, ok := cm.Data["gongan_link"]; ok {
		site.GonganBeianLink = gonganLink
	}
}

func (tr *ThemeRouter) loadAuthorConfig(ctx context.Context, site *SiteData) {
	cm := tr.getConfigMap(ctx, "author-info")
	if cm == nil {
		return
	}

	if name, ok := cm.Data["author_name"]; ok {
		site.AuthorName = name
	}
	if bio, ok := cm.Data["author_bio"]; ok {
		site.AuthorBio = bio
	}
	if avatar, ok := cm.Data["author_avatar"]; ok {
		site.AuthorAvatar = avatar
	}
	if url, ok := cm.Data["author_url"]; ok {
		site.AuthorURL = url
	}
}

func (tr *ThemeRouter) loadSocialConfig(ctx context.Context, site *SiteData) {
	cm := tr.getConfigMap(ctx, "social-links")
	if cm == nil {
		return
	}

	linksStr, ok := cm.Data["links"]
	if !ok || linksStr == "" {
		return
	}

	var links []map[string]interface{}
	if err := json.Unmarshal([]byte(linksStr), &links); err != nil {
		return
	}

	for _, link := range links {
		name := ""
		url := ""
		icon := ""
		external := true
		if n, ok := link["name"].(string); ok {
			name = n
		}
		if u, ok := link["url"].(string); ok {
			url = u
		}
		if i, ok := link["icon"].(string); ok {
			icon = i
		}
		site.SocialLinks = append(site.SocialLinks, SocialLink{
			Name:     name,
			Url:      url,
			Icon:     icon,
			External: external,
		})
	}
}
