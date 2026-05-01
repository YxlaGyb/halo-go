package router

import (
	"context"
	"strconv"

	"openolah/internal/extension/content"
	"openolah/internal/extension/resource"
)

func (tr *ThemeRouter) loadSiteData(ctx context.Context) SiteData {
	site := SiteData{
		Title:                   "Openolah",
		Description:             "",
		URL:                     "",
		Logo:                    "",
		Subtitle:                "",
		BannerEnable:            true,
		BannerSrc:               "/themes/theme-fuwari/assets/images/demo-banner.png",
		BannerPosition:          "center",
		BannerCreditEnable:      false,
		BannerCreditText:        "",
		BannerCreditUrl:         "",
		ColorScheme:             "auto",
		EnableChangeColorScheme: true,
		ThemeColorFixed:         false,
		AuthorName:              "",
		AuthorBio:               "",
		AuthorAvatar:            "",
		AuthorURL:               "",
		ThemeColorHue:           250,
		NavLinks:                []NavLink{},
		SocialLinks:             []SocialLink{},
		ICP:                     "",
		ICPLink:                 "",
		GonganBeian:             "",
		GonganBeianLink:         "",
		PostsPerPage:            10,
		TOCEnable:               false,
		TOCDepth:                2,
		ProfileEnable:           true,
		ProfileAutoName:         false,
		ProfileAutoBio:          false,
		ProfileAutoAvatar:       false,
		ProfileName:             "Fuwari",
		ProfileBio:              "Lorem ipsum dolor sit amet, consectetur adipiscing elit.",
		ProfileAvatar:           "/themes/theme-fuwari/assets/images/demo-avatar.png",
		ProfileURL:              "/about",
		ProfileSocialMedia:      []ProfileSocialLink{},
		SidebarWidgets:          []SidebarWidget{},
		FooterInfo:              "",
	}

	tr.loadThemeConfig(ctx, &site)
	tr.loadSiteInfoConfig(ctx, &site)
	tr.loadMenuConfig(ctx, &site)
	tr.loadBeianConfig(ctx, &site)
	tr.loadAuthorConfig(ctx, &site)
	tr.loadSocialConfig(ctx, &site)

	if len(site.NavLinks) == 0 {
		site.NavLinks = []NavLink{
			{Name: "首页", Url: "/"},
			{Name: "归档", Url: "/archives"},
		}
	}

	return site
}

func (tr *ThemeRouter) loadTagNameMap(ctx context.Context) map[string]string {
	tagNameMap := make(map[string]string)

	tagGVK := resource.GroupVersionKind{
		Group:   content.TagGroup,
		Version: content.TagVersion,
		Kind:    content.TagKind,
	}

	opts := resource.ListOptions{}
	extensions, err := tr.client.List(ctx, tagGVK, opts)
	if err != nil {
		return tagNameMap
	}

	for _, ext := range extensions {
		if tag, ok := ext.(*content.Tag); ok {
			tagNameMap[tag.Metadata.Name] = tag.Spec.DisplayName
		}
	}

	return tagNameMap
}

func (tr *ThemeRouter) loadAllTags(ctx context.Context) []*content.Tag {
	tags := make([]*content.Tag, 0)

	tagGVK := resource.GroupVersionKind{
		Group:   content.TagGroup,
		Version: content.TagVersion,
		Kind:    content.TagKind,
	}

	opts := resource.ListOptions{}
	extensions, err := tr.client.List(ctx, tagGVK, opts)
	if err != nil {
		return tags
	}

	for _, ext := range extensions {
		if tag, ok := ext.(*content.Tag); ok {
			tags = append(tags, tag)
		}
	}

	return tags
}

func parseBool(s string, defaultValue bool) bool {
	if b, err := strconv.ParseBool(s); err == nil {
		return b
	}
	return defaultValue
}

func parseIntDefault(s string, defaultValue int) int {
	if i, err := strconv.Atoi(s); err == nil {
		return i
	}
	return defaultValue
}
