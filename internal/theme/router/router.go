package router

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"
	"sync"
	"time"

	"openolah/internal/extension/content"
	"openolah/internal/extension/core"
	"openolah/internal/extension/resource"
	"openolah/internal/extension/settings"
	"openolah/internal/theme"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type PageData struct {
	Site            SiteData
	Posts           []*content.Post
	Post            *content.Post
	Page            *content.SinglePage
	Tag             *content.Tag
	Category        *content.Category
	Tags            interface{}
	Categories      interface{}
	PageType        string
	TotalPosts      int
	TotalCategories int
	Pagination      *PaginationData
	CurrentYear     int
	WordCount       int
	ReadTime        int
	Stats           PostStatsView
	ArchivePosts    map[int][]*content.Post
	TagNameMap      map[string]string // tag name -> display name
}

type PostStatsView struct {
	Visit   int
	Upvote  int
	Comment int
}

type PaginationData struct {
	Page     int
	Size     int
	Total    int
	HasPrev  bool
	HasNext  bool
	PrevPage int
	NextPage int
	Pages    []int
}

type SiteData struct {
	Title                   string
	Description             string
	URL                     string
	Logo                    string
	Subtitle                string
	BannerEnable            bool
	BannerSrc               string
	BannerPosition          string
	BannerCreditEnable      bool
	BannerCreditText        string
	BannerCreditUrl         string
	ColorScheme             string
	EnableChangeColorScheme bool
	ThemeColorFixed         bool
	AuthorName              string
	AuthorBio               string
	AuthorAvatar            string
	AuthorURL               string
	ThemeColorHue           int
	NavLinks                []NavLink
	SocialLinks             []SocialLink
	ICP                     string
	ICPLink                 string
	GonganBeian             string
	GonganBeianLink         string
	PostsPerPage            int
	TOCEnable               bool
	TOCDepth                int
	ProfileEnable           bool
	ProfileAutoName         bool
	ProfileAutoBio          bool
	ProfileAutoAvatar       bool
	ProfileName             string
	ProfileBio              string
	ProfileAvatar           string
	ProfileURL              string
	ProfileSocialMedia      []ProfileSocialLink
	SidebarWidgets          []SidebarWidget
	FooterInfo              string
}

type NavLink struct {
	Name     string
	Url      string
	Icon     string
	External bool
}

type SocialLink struct {
	Name     string
	Url      string
	Icon     string
	External bool
}

type ProfileSocialLink struct {
	Icon    string
	Url     string
	Text    string
	UrlType string
}

type SidebarWidget struct {
	Value string
	HTML  string
}

type ThemeRouter struct {
	engine         *gin.Engine
	themeManager   *theme.ThemeManager
	templateEngine *theme.TemplateEngine
	client         resource.ExtensionClient
	db             *gorm.DB
	mu             sync.RWMutex
}

func NewThemeRouter(engine *gin.Engine, themeManager *theme.ThemeManager, templateEngine *theme.TemplateEngine, client resource.ExtensionClient, db *gorm.DB) *ThemeRouter {
	return &ThemeRouter{
		engine:         engine,
		themeManager:   themeManager,
		templateEngine: templateEngine,
		client:         client,
		db:             db,
	}
}

func (tr *ThemeRouter) RegisterRoutes() {
	tr.engine.GET("/page/:slug", tr.handlePage)
	tr.engine.GET("/about", tr.handleAboutPage)
	tr.engine.GET("/post/:slug", tr.handlePost)
	tr.engine.GET("/category/:slug", tr.handleCategory)
	tr.engine.GET("/tag/:slug", tr.handleTag)
	tr.engine.GET("/archives", tr.handleArchives)
}

func (tr *ThemeRouter) handlePost(c *gin.Context) {
	slug := c.Param("slug")

	theme := tr.themeManager.GetActiveTheme()
	if theme == nil {
		c.String(http.StatusNotFound, "No active theme")
		return
	}

	postGVK := resource.GroupVersionKind{
		Group:   content.PostGroup,
		Version: content.PostVersion,
		Kind:    content.PostKind,
	}

	opts := resource.ListOptions{
		Labels: map[string]string{
			content.PostLabelPublished: "true",
		},
	}

	extensions, err := tr.client.List(context.Background(), postGVK, opts)
	if err != nil {
		c.String(http.StatusNotFound, "Post not found")
		return
	}

	var post *content.Post
	for _, ext := range extensions {
		if p, ok := ext.(*content.Post); ok && p.Spec.Slug == slug {
			post = p
			break
		}
	}

	if post == nil {
		c.String(http.StatusNotFound, "Post not found")
		return
	}

	// Increment visit count
	tr.incrementPostVisit(post.Metadata.Name)

	// Load content from snapshot
	// Priority: headSnapshot (latest edit) > releaseSnapshot (published)
	if post.Spec.HeadSnapshot != "" {
		snapshot := content.NewSnapshot(post.Spec.HeadSnapshot)
		if err := tr.client.Get(context.Background(), post.Spec.HeadSnapshot, snapshot); err == nil {
			post.SetContent(snapshot.Spec.Content)
		}
	} else if post.Spec.ReleaseSnapshot != "" {
		snapshot := content.NewSnapshot(post.Spec.ReleaseSnapshot)
		if err := tr.client.Get(context.Background(), post.Spec.ReleaseSnapshot, snapshot); err == nil {
			post.SetContent(snapshot.Spec.Content)
		}
	}

	// Load complete site data
	site := tr.loadSiteData(c.Request.Context())

	// Calculate word count and read time
	contentText := post.Content()
	wordCount := len(contentText) / 3 // Rough estimate: 3 chars per word on average
	readTime := wordCount / 200       // Assuming 200 words per minute
	if readTime < 1 {
		readTime = 1
	}

	// Get post stats from Counter extension
	stats := tr.getPostStats(post.Metadata.Name)

	// Load all tags for sidebar
	tags := tr.loadAllTags(c.Request.Context())

	data := PageData{
		Site:        site,
		Post:        post,
		WordCount:   wordCount,
		ReadTime:    readTime,
		Stats:       stats,
		Tags:        tags,
	}

	tr.renderTemplate(c, "post.html", data)
}

func (tr *ThemeRouter) handlePage(c *gin.Context) {
	slug := c.Param("slug")

	theme := tr.themeManager.GetActiveTheme()
	if theme == nil {
		c.String(http.StatusNotFound, "No active theme")
		return
	}

	pageGVK := resource.GroupVersionKind{
		Group:   content.SinglePageGroup,
		Version: content.SinglePageVersion,
		Kind:    content.SinglePageKind,
	}

	opts := resource.ListOptions{
		Labels: map[string]string{
			content.PostLabelPublished: "true",
		},
	}

	extensions, err := tr.client.List(context.Background(), pageGVK, opts)
	if err != nil {
		c.String(http.StatusNotFound, "Page not found")
		return
	}

	var page *content.SinglePage
	for _, ext := range extensions {
		if p, ok := ext.(*content.SinglePage); ok && p.Spec.Slug == slug {
			page = p
			break
		}
	}

	if page == nil {
		c.String(http.StatusNotFound, "Page not found")
		return
	}

	// Load content from snapshot
	// Priority: headSnapshot (latest edit) > releaseSnapshot (published)
	if page.Spec.HeadSnapshot != "" {
		snapshot := content.NewSnapshot(page.Spec.HeadSnapshot)
		if err := tr.client.Get(context.Background(), page.Spec.HeadSnapshot, snapshot); err == nil {
			page.SetContent(snapshot.Spec.Content)
		}
	} else if page.Spec.ReleaseSnapshot != "" {
		snapshot := content.NewSnapshot(page.Spec.ReleaseSnapshot)
		if err := tr.client.Get(context.Background(), page.Spec.ReleaseSnapshot, snapshot); err == nil {
			page.SetContent(snapshot.Spec.Content)
		}
	}

	// Load complete site data
	site := tr.loadSiteData(c.Request.Context())

	data := PageData{
		Site: site,
		Page: page,
	}

	tr.renderTemplate(c, "page.html", data)
}

func (tr *ThemeRouter) handleAboutPage(c *gin.Context) {
	tr.handlePageBySlug(c, "about")
}

func (tr *ThemeRouter) handlePageBySlug(c *gin.Context, slug string) {
	theme := tr.themeManager.GetActiveTheme()
	if theme == nil {
		c.String(http.StatusNotFound, "No active theme")
		return
	}

	pageGVK := resource.GroupVersionKind{
		Group:   content.SinglePageGroup,
		Version: content.SinglePageVersion,
		Kind:    content.SinglePageKind,
	}

	opts := resource.ListOptions{
		Labels: map[string]string{
			content.PostLabelPublished: "true",
		},
	}

	extensions, err := tr.client.List(context.Background(), pageGVK, opts)
	if err != nil {
		c.String(http.StatusNotFound, "Page not found")
		return
	}

	var page *content.SinglePage
	for _, ext := range extensions {
		if p, ok := ext.(*content.SinglePage); ok && p.Spec.Slug == slug {
			page = p
			break
		}
	}

	if page == nil {
		c.String(http.StatusNotFound, "Page not found")
		return
	}

	// Load content from snapshot
	// Priority: headSnapshot (latest edit) > releaseSnapshot (published)
	if page.Spec.HeadSnapshot != "" {
		snapshot := content.NewSnapshot(page.Spec.HeadSnapshot)
		if err := tr.client.Get(context.Background(), page.Spec.HeadSnapshot, snapshot); err == nil {
			page.SetContent(snapshot.Spec.Content)
		}
	} else if page.Spec.ReleaseSnapshot != "" {
		snapshot := content.NewSnapshot(page.Spec.ReleaseSnapshot)
		if err := tr.client.Get(context.Background(), page.Spec.ReleaseSnapshot, snapshot); err == nil {
			page.SetContent(snapshot.Spec.Content)
		}
	}

	site := tr.loadSiteData(c.Request.Context())

	// Load all tags for sidebar
	tags := tr.loadAllTags(c.Request.Context())

	data := PageData{
		Site: site,
		Page: page,
		Tags: tags,
	}

	tr.renderTemplate(c, "page.html", data)
}

func (tr *ThemeRouter) handleCategory(c *gin.Context) {
	slug := c.Param("slug")

	theme := tr.themeManager.GetActiveTheme()
	if theme == nil {
		c.String(http.StatusNotFound, "No active theme")
		return
	}

	categoryGVK := resource.GroupVersionKind{
		Group:   content.CategoryGroup,
		Version: content.CategoryVersion,
		Kind:    content.CategoryKind,
	}

	opts := resource.ListOptions{}
	extensions, err := tr.client.List(context.Background(), categoryGVK, opts)
	if err != nil {
		c.String(http.StatusNotFound, "Category not found")
		return
	}

	var category *content.Category
	for _, ext := range extensions {
		if cat, ok := ext.(*content.Category); ok && cat.Spec.Slug == slug {
			category = cat
			break
		}
	}

	if category == nil {
		c.String(http.StatusNotFound, "Category not found")
		return
	}

	page := c.DefaultQuery("page", "1")
	pageSize := 10

	postGVK := resource.GroupVersionKind{
		Group:   content.PostGroup,
		Version: content.PostVersion,
		Kind:    content.PostKind,
	}

	postOpts := resource.ListOptions{
		Page:     parseInt(page, 1),
		PageSize: pageSize,
		Labels: map[string]string{
			content.PostLabelPublished: "true",
		},
		SortBy:   "creationTimestamp",
		SortDesc: true,
	}

	postExtensions, err := tr.client.List(context.Background(), postGVK, postOpts)
	if err != nil {
		c.String(http.StatusInternalServerError, "Failed to load posts")
		return
	}

	posts := make([]*content.Post, 0)
	for _, ext := range postExtensions {
		if post, ok := ext.(*content.Post); ok {
			for _, catName := range post.Spec.Categories {
				if catName == category.Metadata.Name {
					posts = append(posts, post)
					break
				}
			}
		}
	}

	// Load complete site data
	site := tr.loadSiteData(c.Request.Context())

	// Load all tags for name mapping and sidebar
	tagNameMap := tr.loadTagNameMap(c.Request.Context())
	tags := tr.loadAllTags(c.Request.Context())

	data := PageData{
		Site:        site,
		Posts:       posts,
		Category:    category,
		TotalPosts:  len(posts),
		Pagination:  &PaginationData{},
		CurrentYear: time.Now().Year(),
		TagNameMap:  tagNameMap,
		Tags:        tags,
	}

	tr.renderTemplate(c, "category.html", data)
}

func (tr *ThemeRouter) handleTag(c *gin.Context) {
	slug := c.Param("slug")

	theme := tr.themeManager.GetActiveTheme()
	if theme == nil {
		c.String(http.StatusNotFound, "No active theme")
		return
	}

	tagGVK := resource.GroupVersionKind{
		Group:   content.TagGroup,
		Version: content.TagVersion,
		Kind:    content.TagKind,
	}

	opts := resource.ListOptions{}
	extensions, err := tr.client.List(context.Background(), tagGVK, opts)
	if err != nil {
		c.String(http.StatusNotFound, "Tag not found")
		return
	}

	var tag *content.Tag
	for _, ext := range extensions {
		if t, ok := ext.(*content.Tag); ok && t.Spec.Slug == slug {
			tag = t
			break
		}
	}

	if tag == nil {
		c.String(http.StatusNotFound, "Tag not found")
		return
	}

	page := c.DefaultQuery("page", "1")
	pageSize := 10

	postGVK := resource.GroupVersionKind{
		Group:   content.PostGroup,
		Version: content.PostVersion,
		Kind:    content.PostKind,
	}

	postOpts := resource.ListOptions{
		Page:     parseInt(page, 1),
		PageSize: pageSize,
		Labels: map[string]string{
			content.PostLabelPublished: "true",
		},
		SortBy:   "creationTimestamp",
		SortDesc: true,
	}

	postExtensions, err := tr.client.List(context.Background(), postGVK, postOpts)
	if err != nil {
		c.String(http.StatusInternalServerError, "Failed to load posts")
		return
	}

	posts := make([]*content.Post, 0)
	for _, ext := range postExtensions {
		if post, ok := ext.(*content.Post); ok {
			for _, tagName := range post.Spec.Tags {
				if tagName == tag.Metadata.Name {
					posts = append(posts, post)
					break
				}
			}
		}
	}

	fmt.Printf("[DEBUG] handleTag: tag=%s, posts count=%d, TotalPosts=%d\n", tag.Spec.Slug, len(posts), len(posts))

	// Load complete site data
	site := tr.loadSiteData(c.Request.Context())

	// Load all tags for name mapping and sidebar
	tagNameMap := tr.loadTagNameMap(c.Request.Context())
	tags := tr.loadAllTags(c.Request.Context())

	data := PageData{
		Site:        site,
		Posts:       posts,
		Tag:         tag,
		TotalPosts:  len(posts),
		Pagination:  &PaginationData{},
		CurrentYear: time.Now().Year(),
		TagNameMap:  tagNameMap,
		Tags:        tags,
	}

	fmt.Printf("[DEBUG] handleTag: data.TotalPosts=%d, len(data.Posts)=%d\n", data.TotalPosts, len(data.Posts))

	tr.renderTemplate(c, "tag.html", data)
}

func (tr *ThemeRouter) handleArchives(c *gin.Context) {
	theme := tr.themeManager.GetActiveTheme()
	if theme == nil {
		c.String(http.StatusNotFound, "No active theme")
		return
	}

	postGVK := resource.GroupVersionKind{
		Group:   content.PostGroup,
		Version: content.PostVersion,
		Kind:    content.PostKind,
	}

	opts := resource.ListOptions{
		Labels: map[string]string{
			content.PostLabelPublished: "true",
		},
		SortBy:   "creationTimestamp",
		SortDesc: true,
	}

	extensions, err := tr.client.List(context.Background(), postGVK, opts)
	if err != nil {
		c.String(http.StatusInternalServerError, "Failed to load posts")
		return
	}

	posts := make([]*content.Post, 0, len(extensions))
	for _, ext := range extensions {
		if post, ok := ext.(*content.Post); ok {
			posts = append(posts, post)
		}
	}

	// Group posts by year
	archivePosts := make(map[int][]*content.Post)
	for _, post := range posts {
		year := post.Metadata.CreationTimestamp.Year()
		archivePosts[year] = append(archivePosts[year], post)
	}

	// Load complete site data
	site := tr.loadSiteData(c.Request.Context())

	// Load all tags for name mapping and sidebar
	tagNameMap := tr.loadTagNameMap(c.Request.Context())
	tags := tr.loadAllTags(c.Request.Context())

	data := PageData{
		Site:         site,
		ArchivePosts: archivePosts,
		TagNameMap:   tagNameMap,
		Tags:         tags,
	}

	tr.renderTemplate(c, "archives.html", data)
}

func (tr *ThemeRouter) renderTemplate(c *gin.Context, templatePath string, data PageData) {
	theme := tr.themeManager.GetActiveTheme()
	if theme == nil {
		c.String(http.StatusNotFound, "No active theme")
		return
	}

	content, err := tr.templateEngine.Render(theme.GetName(), templatePath, data)
	if err != nil {
		fmt.Printf("Template render error: %v\n", err)
		c.String(http.StatusInternalServerError, "Template render error")
		return
	}

	c.Header("Content-Type", "text/html; charset=utf-8")
	c.String(http.StatusOK, content)
}

func parseInt(s string, defaultValue int) int {
	var n int
	if _, err := fmt.Sscanf(s, "%d", &n); err != nil {
		return defaultValue
	}
	return n
}

// incrementPostVisit increments the visit count for a post
func (tr *ThemeRouter) incrementPostVisit(postName string) {
	// Create counter with proper GVK set
	counter := core.NewCounter(postName)

	// Try to get existing counter
	if err := tr.client.Get(context.Background(), postName, counter); err == nil {
		// Counter exists, increment visit
		counter.Spec.Visit++
		tr.client.Update(context.Background(), counter)
		return
	}

	// Counter doesn't exist, create a new one with visit = 1
	counter.Spec.Visit = 1
	tr.client.Create(context.Background(), counter)
}

// getPostStats gets the stats for a post from Counter extension
func (tr *ThemeRouter) getPostStats(postName string) PostStatsView {
	// Create counter with proper GVK set
	counter := core.NewCounter(postName)

	// Try to get counter with post name
	if err := tr.client.Get(context.Background(), postName, counter); err == nil {
		return PostStatsView{
			Visit:   int(counter.Spec.Visit),
			Upvote:  int(counter.Spec.Upvote),
			Comment: int(counter.Spec.ApprovedComment),
		}
	}

	// Try alternative name format (posts-{name})
	altName := "posts-" + postName
	if err := tr.client.Get(context.Background(), altName, counter); err == nil {
		return PostStatsView{
			Visit:   int(counter.Spec.Visit),
			Upvote:  int(counter.Spec.Upvote),
			Comment: int(counter.Spec.ApprovedComment),
		}
	}

	// Try another format (post-{name})
	altName2 := "post-" + postName
	if err := tr.client.Get(context.Background(), altName2, counter); err == nil {
		return PostStatsView{
			Visit:   int(counter.Spec.Visit),
			Upvote:  int(counter.Spec.Upvote),
			Comment: int(counter.Spec.ApprovedComment),
		}
	}

	return PostStatsView{Visit: 0, Upvote: 0, Comment: 0}
}

// loadSiteData loads complete site data including theme configuration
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

	// Try to load theme config from ConfigMap
	configMapName := "theme-fuwari-json-config"
	cm := settings.NewConfigMap(configMapName)
	if err := tr.client.Get(ctx, configMapName, cm); err == nil && cm.Data != nil {
		// Parse base config
		if baseStr, ok := cm.Data["base"]; ok && baseStr != "" {
			var baseConfig map[string]interface{}
			if err := json.Unmarshal([]byte(baseStr), &baseConfig); err == nil {
				// Parse themeColor
				if themeColor, ok := baseConfig["themeColor"].(map[string]interface{}); ok {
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
				// Parse banner
				if banner, ok := baseConfig["banner"].(map[string]interface{}); ok {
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
			}
		}

		// Parse style config
		if styleStr, ok := cm.Data["style"]; ok && styleStr != "" {
			var styleConfig map[string]interface{}
			if err := json.Unmarshal([]byte(styleStr), &styleConfig); err == nil {
				if colorScheme, ok := styleConfig["color_scheme"].(string); ok {
					site.ColorScheme = colorScheme
				}
				if enableChange, ok := styleConfig["enable_change_color_scheme"].(bool); ok {
					site.EnableChangeColorScheme = enableChange
				}
			}
		}

		// Parse profile config
		if profileStr, ok := cm.Data["profile"]; ok && profileStr != "" {
			var profileConfig map[string]interface{}
			if err := json.Unmarshal([]byte(profileStr), &profileConfig); err == nil {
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
		}

		// Parse sidebar config
		if sidebarStr, ok := cm.Data["sidebar"]; ok && sidebarStr != "" {
			var sidebarConfig map[string]interface{}
			if err := json.Unmarshal([]byte(sidebarStr), &sidebarConfig); err == nil {
				if widgets, ok := sidebarConfig["widgets"].([]interface{}); ok {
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
			}
		}

		// Parse post config
		if postStr, ok := cm.Data["post"]; ok && postStr != "" {
			var postConfig map[string]interface{}
			if err := json.Unmarshal([]byte(postStr), &postConfig); err == nil {
				if toc, ok := postConfig["toc"].(map[string]interface{}); ok {
					if enable, ok := toc["enable"].(bool); ok {
						site.TOCEnable = enable
					}
					if depth, ok := toc["max_depth"].(float64); ok {
						site.TOCDepth = int(depth)
					}
				}
			}
		}
	}

	// Load site info from ConfigMap
	siteConfigMap := settings.NewConfigMap("site-info")
	if err := tr.client.Get(ctx, "site-info", siteConfigMap); err == nil && siteConfigMap.Data != nil {
		if title, ok := siteConfigMap.Data["site_title"]; ok {
			site.Title = title
		}
		if desc, ok := siteConfigMap.Data["site_description"]; ok {
			site.Description = desc
		}
		if url, ok := siteConfigMap.Data["external_url"]; ok {
			site.URL = url
		}
		if logo, ok := siteConfigMap.Data["site_logo"]; ok {
			site.Logo = logo
		}
		if subtitle, ok := siteConfigMap.Data["site_subtitle"]; ok {
			site.Subtitle = subtitle
		}
	}

	// Load menu/nav links from ConfigMap
	menuConfigMap := settings.NewConfigMap("menu-primary")
	if err := tr.client.Get(ctx, "menu-primary", menuConfigMap); err == nil && menuConfigMap.Data != nil {
		if menuItemsStr, ok := menuConfigMap.Data["menuItems"]; ok && menuItemsStr != "" {
			var menuItems []map[string]interface{}
			if err := json.Unmarshal([]byte(menuItemsStr), &menuItems); err == nil {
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
		}
	}

	// Default nav links if none configured
	if len(site.NavLinks) == 0 {
		site.NavLinks = []NavLink{
			{Name: "首页", Url: "/"},
			{Name: "归档", Url: "/archives"},
		}
	}

	// Load beian info from ConfigMap
	beianConfigMap := settings.NewConfigMap("beian-config")
	if err := tr.client.Get(ctx, "beian-config", beianConfigMap); err == nil && beianConfigMap.Data != nil {
		if icp, ok := beianConfigMap.Data["icp_text"]; ok {
			site.ICP = icp
		}
		if icpLink, ok := beianConfigMap.Data["icp_link"]; ok {
			site.ICPLink = icpLink
		}
		if gongan, ok := beianConfigMap.Data["gongan_text"]; ok {
			site.GonganBeian = gongan
		}
		if gonganLink, ok := beianConfigMap.Data["gongan_link"]; ok {
			site.GonganBeianLink = gonganLink
		}
	}

	// Load author info from ConfigMap
	authorConfigMap := settings.NewConfigMap("author-info")
	if err := tr.client.Get(ctx, "author-info", authorConfigMap); err == nil && authorConfigMap.Data != nil {
		if name, ok := authorConfigMap.Data["author_name"]; ok {
			site.AuthorName = name
		}
		if bio, ok := authorConfigMap.Data["author_bio"]; ok {
			site.AuthorBio = bio
		}
		if avatar, ok := authorConfigMap.Data["author_avatar"]; ok {
			site.AuthorAvatar = avatar
		}
		if url, ok := authorConfigMap.Data["author_url"]; ok {
			site.AuthorURL = url
		}
	}

	// Load social links from ConfigMap
	socialConfigMap := settings.NewConfigMap("social-links")
	if err := tr.client.Get(ctx, "social-links", socialConfigMap); err == nil && socialConfigMap.Data != nil {
		if linksStr, ok := socialConfigMap.Data["links"]; ok && linksStr != "" {
			var links []map[string]interface{}
			if err := json.Unmarshal([]byte(linksStr), &links); err == nil {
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

// parseBool parses a string to bool, returns defaultValue on error
func parseBool(s string, defaultValue bool) bool {
	if b, err := strconv.ParseBool(s); err == nil {
		return b
	}
	return defaultValue
}

// parseInt parses a string to int, returns defaultValue on error
func parseIntDefault(s string, defaultValue int) int {
	if i, err := strconv.Atoi(s); err == nil {
		return i
	}
	return defaultValue
}
