package console

import (
	"github.com/gin-gonic/gin"

	handlerConsole "openolah/internal/handler/console"
	"openolah/internal/router"
)

type ThemeRouter struct{}

func NewThemeRouter() *ThemeRouter {
	return &ThemeRouter{}
}

func (r *ThemeRouter) Register(engine *gin.Engine, deps *router.Dependencies) {
	consoleGroup := engine.Group(router.GroupVersionConsole.Path())
	{
		consoleGroup.GET("/themes", handlerConsole.ListThemes)
		consoleGroup.GET("/themes/active", handlerConsole.GetActiveTheme)
		consoleGroup.GET("/themes/-/activation", handlerConsole.GetActiveTheme)
		consoleGroup.POST("/themes/-/install-from-uri", handlerConsole.InstallThemeFromUri)
		consoleGroup.POST("/themes/-/install", handlerConsole.InstallThemeFromZip)
		consoleGroup.GET("/themes/:name", handlerConsole.GetTheme)
		consoleGroup.POST("/themes/:name/install", handlerConsole.InstallTheme)
		consoleGroup.DELETE("/themes/:name", handlerConsole.UninstallTheme)
		consoleGroup.PUT("/themes/:name/activation", handlerConsole.ActivateTheme)
		consoleGroup.GET("/themes/:name/templates", handlerConsole.ListThemeTemplates)
		consoleGroup.GET("/themes/:name/setting", handlerConsole.GetThemeSettings)
		consoleGroup.PUT("/themes/:name/setting", handlerConsole.UpdateThemeSettings)
		consoleGroup.GET("/themes/:name/settings", handlerConsole.GetThemeSettings)
		consoleGroup.PUT("/themes/:name/settings", handlerConsole.UpdateThemeSettings)
		consoleGroup.GET("/themes/:name/json-config", handlerConsole.GetThemeJsonConfig)
		consoleGroup.PUT("/themes/:name/json-config", handlerConsole.UpdateThemeJsonConfig)
	}
}
