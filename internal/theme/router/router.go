package router

import (
	"context"
	"fmt"
	"net/http"
	"sync"
	"time"

	"openolah/internal/extension/content"
	"openolah/internal/extension/core"
	"openolah/internal/extension/resource"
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

	if post.Spec.ReleaseSnapshot != "" {
		snapshot := content.NewSnapshot(post.Spec.ReleaseSnapshot)
		if err := tr.client.Get(context.Background(), post.Spec.ReleaseSnapshot, snapshot); err == nil {
			post.SetContent(snapshot.Spec.Content)
		}
	} else if post.Spec.HeadSnapshot != "" {
		snapshot := content.NewSnapshot(post.Spec.HeadSnapshot)
		if err := tr.client.Get(context.Background(), post.Spec.HeadSnapshot, snapshot); err == nil {
			post.SetContent(snapshot.Spec.Content)
		}
	}

	var site SiteData
	site.Title = "Openolah"

	// Calculate word count and read time
	contentText := post.Content()
	wordCount := len(contentText) / 3 // Rough estimate: 3 chars per word on average
	readTime := wordCount / 200       // Assuming 200 words per minute
	if readTime < 1 {
		readTime = 1
	}

	// Get post stats from Counter extension
	stats := tr.getPostStats(post.Metadata.Name)

	data := PageData{
		Site:        site,
		Post:        post,
		WordCount:   wordCount,
		ReadTime:    readTime,
		Stats:       stats,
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

	if page.Spec.ReleaseSnapshot != "" {
		snapshot := content.NewSnapshot(page.Spec.ReleaseSnapshot)
		if err := tr.client.Get(context.Background(), page.Spec.ReleaseSnapshot, snapshot); err == nil {
			page.SetContent(snapshot.Spec.Content)
		}
	} else if page.Spec.HeadSnapshot != "" {
		snapshot := content.NewSnapshot(page.Spec.HeadSnapshot)
		if err := tr.client.Get(context.Background(), page.Spec.HeadSnapshot, snapshot); err == nil {
			page.SetContent(snapshot.Spec.Content)
		}
	}

	var site SiteData
	site.Title = "Openolah"

	data := PageData{
		Site: site,
		Page: page,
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

	var site SiteData
	site.Title = "Openolah"

	data := PageData{
		Site:        site,
		Posts:       posts,
		Category:    category,
		TotalPosts:  len(posts),
		Pagination:  &PaginationData{},
		CurrentYear: time.Now().Year(),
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

	var site SiteData
	site.Title = "Openolah"

	data := PageData{
		Site:        site,
		Posts:       posts,
		Tag:         tag,
		TotalPosts:  len(posts),
		Pagination:  &PaginationData{},
		CurrentYear: time.Now().Year(),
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

	var site SiteData
	site.Title = "Openolah"

	data := PageData{
		Site:         site,
		ArchivePosts: archivePosts,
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
