package router

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"sync"

	"openolah/internal/extension/content"
	"openolah/internal/extension/resource"

	"github.com/gin-gonic/gin"
)

type Theme struct {
	Metadata    Metadata
	InstallPath string
	Active      bool
	mu          sync.RWMutex
}

func (t *Theme) GetName() string {
	return t.Metadata.Name
}

func (t *Theme) GetStaticPath() string {
	return t.InstallPath + "/static"
}

type Metadata struct {
	Name        string
	Version     string
	Description string
	Author      string
	Preview     string
}

type PageData struct {
	Site       SiteData
	Posts      interface{}
	Post       interface{}
	Page       interface{}
	Tags       interface{}
	Categories interface{}
}

type SiteData struct {
	Title       string
	Description string
	URL         string
	Logo        string
}

type ThemeRouter struct {
	engine       *gin.Engine
	themeManager interface {
		GetActiveTheme() *Theme
		Get(name string) (*Theme, bool)
		List() []*Theme
		SetActiveTheme(name string) error
	}
	templateEngine interface {
		Render(themeName string, templatePath string, data interface{}) (string, error)
		RenderToWriter(themeName string, templatePath string, data interface{}, w io.Writer) error
		ListTemplates(themeName string) ([]string, error)
		CompileTemplate(themeName string, templatePath string) (interface{}, error)
		ReloadTheme(themeName string) error
	}
	client resource.ExtensionClient
	mu     sync.RWMutex
}

func NewThemeRouter(engine *gin.Engine, themeManager interface {
	GetActiveTheme() *Theme
	Get(name string) (*Theme, bool)
	List() []*Theme
	SetActiveTheme(name string) error
}, templateEngine interface {
	Render(themeName string, templatePath string, data interface{}) (string, error)
	RenderToWriter(themeName string, templatePath string, data interface{}, w io.Writer) error
	ListTemplates(themeName string) ([]string, error)
	CompileTemplate(themeName string, templatePath string) (interface{}, error)
	ReloadTheme(themeName string) error
}, client resource.ExtensionClient) *ThemeRouter {
	return &ThemeRouter{
		engine:         engine,
		themeManager:   themeManager,
		templateEngine: templateEngine,
		client:         client,
	}
}

func (tr *ThemeRouter) RegisterRoutes() {
	tr.engine.GET("/", tr.handleHome)
	tr.engine.GET("/page/:slug", tr.handlePage)
	tr.engine.GET("/post/:slug", tr.handlePost)
	tr.engine.GET("/category/:slug", tr.handleCategory)
	tr.engine.GET("/tag/:slug", tr.handleTag)
	tr.engine.GET("/archives", tr.handleArchives)

	public := tr.engine.Group("")
	public.Use()
	{
		public.GET("/assets/*path", tr.handleStatic)
		public.GET("/static/*path", tr.handleStatic)
	}
}

func (tr *ThemeRouter) handleHome(c *gin.Context) {
	theme := tr.themeManager.GetActiveTheme()
	if theme == nil {
		c.String(http.StatusNotFound, "No active theme")
		return
	}

	page := c.DefaultQuery("page", "1")
	pageSize := 10

	postGVK := resource.GroupVersionKind{
		Group:   content.PostGroup,
		Version: content.PostVersion,
		Kind:    content.PostKind,
	}

	opts := resource.ListOptions{
		Page:     parseInt(page, 1),
		PageSize: pageSize,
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

	var site SiteData
	site.Title = "Openolah"

	data := PageData{
		Site:  site,
		Posts: posts,
	}

	tr.renderTemplate(c, "index.html", data)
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

	var site SiteData
	site.Title = "Openolah"

	data := PageData{
		Site: site,
		Post: post,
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
		Site:  site,
		Posts: posts,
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

	var site SiteData
	site.Title = "Openolah"

	data := PageData{
		Site:  site,
		Posts: posts,
	}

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

	var site SiteData
	site.Title = "Openolah"

	data := PageData{
		Site:  site,
		Posts: posts,
	}

	tr.renderTemplate(c, "archives.html", data)
}

func (tr *ThemeRouter) handleStatic(c *gin.Context) {
	path := c.Param("path")

	theme := tr.themeManager.GetActiveTheme()
	if theme == nil {
		c.String(http.StatusNotFound, "No active theme")
		return
	}

	staticPath := theme.GetStaticPath()
	fullPath := staticPath + path

	c.File(fullPath)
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
