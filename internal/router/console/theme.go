package console

import (
	"github.com/gin-gonic/gin"

	"openolah/internal/handlers"
	"openolah/internal/router"
)

type ThemeRouter struct{}

func NewThemeRouter() *ThemeRouter {
	return &ThemeRouter{}
}

func (r *ThemeRouter) Register(engine *gin.Engine, deps *router.Dependencies) {
	console := engine.Group(router.GroupVersionConsole.Path())
	{
		console.GET("/themes", handlers.ListThemes)
		console.GET("/themes/active", handlers.GetActiveTheme)
		console.GET("/themes/-/activation", handlers.GetActiveTheme)
		console.POST("/themes/-/install-from-uri", handlers.InstallThemeFromUri)
		console.POST("/themes/-/install", handlers.InstallThemeFromZip)
		console.GET("/themes/:name", handlers.GetTheme)
		console.POST("/themes/:name/install", handlers.InstallTheme)
		console.DELETE("/themes/:name", handlers.UninstallTheme)
		console.PUT("/themes/:name/activation", handlers.ActivateTheme)
		console.GET("/themes/:name/templates", handlers.ListThemeTemplates)
		console.GET("/themes/:name/setting", handlers.GetThemeSettings)
		console.PUT("/themes/:name/setting", handlers.UpdateThemeSettings)
		// Keep backward compatibility
		console.GET("/themes/:name/settings", handlers.GetThemeSettings)
		console.PUT("/themes/:name/settings", handlers.UpdateThemeSettings)
		// Theme JSON config endpoints
		console.GET("/themes/:name/json-config", handlers.GetThemeJsonConfig)
		console.PUT("/themes/:name/json-config", handlers.UpdateThemeJsonConfig)
	}
}
