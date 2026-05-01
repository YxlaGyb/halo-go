package router

import (
	"fmt"
	"sync"

	"openolah/internal/extension/resource"
	"openolah/internal/theme"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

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

func parseInt(s string, defaultValue int) int {
	var n int
	if _, err := fmt.Sscanf(s, "%d", &n); err != nil {
		return defaultValue
	}
	return n
}
