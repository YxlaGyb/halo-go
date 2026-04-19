package router

import (
	"fmt"
	"io"
	"net/http"
	"sync"

	"openolah/internal/models"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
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
	db *gorm.DB
	mu sync.RWMutex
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
}, db *gorm.DB) *ThemeRouter {
	return &ThemeRouter{
		engine:         engine,
		themeManager:   themeManager,
		templateEngine: templateEngine,
		db:             db,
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

	var posts []models.Post
	var total int64

	query := tr.db.Model(&models.Post{}).Where("status = ?", "PUBLISHED")
	query.Count(&total)

	offset := (parseInt(page, 1) - 1) * pageSize
	if err := query.Preload("Categories").Preload("Tags").
		Order("created_at DESC").
		Limit(pageSize).
		Offset(offset).
		Find(&posts).Error; err != nil {
		c.String(http.StatusInternalServerError, "Failed to load posts")
		return
	}

	var site SiteData
	tr.db.Where("key = ?", "site_title").First(&site)
	if site.Title == "" {
		site.Title = "Openolah"
	}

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

	var post models.Post
	if err := tr.db.Where("slug = ? AND status = ?", slug, "PUBLISHED").Preload("Categories").Preload("Tags").First(&post).Error; err != nil {
		c.String(http.StatusNotFound, "Post not found")
		return
	}

	tr.db.Model(&post).Update("visits", gorm.Expr("visits + ?", 1))

	var site SiteData
	tr.db.Where("key = ?", "site_title").First(&site)
	if site.Title == "" {
		site.Title = "Openolah"
	}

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

	var page models.Page
	if err := tr.db.Where("slug = ? AND status = ?", slug, "PUBLISHED").First(&page).Error; err != nil {
		c.String(http.StatusNotFound, "Page not found")
		return
	}

	var site SiteData
	tr.db.Where("key = ?", "site_title").First(&site)
	if site.Title == "" {
		site.Title = "Openolah"
	}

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

	var category models.Category
	if err := tr.db.Where("slug = ?", slug).First(&category).Error; err != nil {
		c.String(http.StatusNotFound, "Category not found")
		return
	}

	page := c.DefaultQuery("page", "1")
	pageSize := 10

	var posts []models.Post
	var total int64

	query := tr.db.Model(&models.Post{}).
		Where("status = ?", "PUBLISHED").
		Joins("JOIN post_categories ON posts.id = post_categories.post_id").
		Where("post_categories.category_id = ?", category.ID)

	query.Count(&total)

	offset := (parseInt(page, 1) - 1) * pageSize
	if err := query.Preload("Categories").Preload("Tags").
		Order("created_at DESC").
		Limit(pageSize).
		Offset(offset).
		Find(&posts).Error; err != nil {
		c.String(http.StatusInternalServerError, "Failed to load posts")
		return
	}

	var site SiteData
	tr.db.Where("key = ?", "site_title").First(&site)
	if site.Title == "" {
		site.Title = "Openolah"
	}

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

	var tag models.Tag
	if err := tr.db.Where("slug = ?", slug).First(&tag).Error; err != nil {
		c.String(http.StatusNotFound, "Tag not found")
		return
	}

	page := c.DefaultQuery("page", "1")
	pageSize := 10

	var posts []models.Post
	var total int64

	query := tr.db.Model(&models.Post{}).
		Where("status = ?", "PUBLISHED").
		Joins("JOIN post_tags ON posts.id = post_tags.post_id").
		Where("post_tags.tag_id = ?", tag.ID)

	query.Count(&total)

	offset := (parseInt(page, 1) - 1) * pageSize
	if err := query.Preload("Categories").Preload("Tags").
		Order("created_at DESC").
		Limit(pageSize).
		Offset(offset).
		Find(&posts).Error; err != nil {
		c.String(http.StatusInternalServerError, "Failed to load posts")
		return
	}

	var site SiteData
	tr.db.Where("key = ?", "site_title").First(&site)
	if site.Title == "" {
		site.Title = "Openolah"
	}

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

	var posts []models.Post
	if err := tr.db.Where("status = ?", "PUBLISHED").
		Order("created_at DESC").
		Find(&posts).Error; err != nil {
		c.String(http.StatusInternalServerError, "Failed to load posts")
		return
	}

	var site SiteData
	tr.db.Where("key = ?", "site_title").First(&site)
	if site.Title == "" {
		site.Title = "Openolah"
	}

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
