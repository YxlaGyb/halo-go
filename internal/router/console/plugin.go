package console

import (
	"github.com/gin-gonic/gin"

	handlerConsole "openolah/internal/handler/console"
	"openolah/internal/middleware"
	"openolah/internal/router"
)

type PluginRouter struct{}

func NewPluginRouter() *PluginRouter {
	return &PluginRouter{}
}

func (r *PluginRouter) Register(engine *gin.Engine, deps *router.Dependencies) {
	consoleGroup := engine.Group(router.GroupVersionConsole.Path())

	consoleGroup.GET("/plugins/-/bundle.js", handlerConsole.GetPluginBundleJS)
	consoleGroup.GET("/plugins/-/bundle.css", handlerConsole.GetPluginBundleCSS)

	protected := consoleGroup.Group("")
	protected.Use(middleware.AuthMiddleware())
	{
		protected.GET("/plugins", handlerConsole.ListPlugins)
		protected.GET("/plugins/:name", handlerConsole.GetPlugin)
		protected.POST("/plugins/install", handlerConsole.InstallPlugin)
		protected.DELETE("/plugins/:name", handlerConsole.UninstallPlugin)
		protected.POST("/plugins/:name/start", handlerConsole.StartPlugin)
		protected.POST("/plugins/:name/stop", handlerConsole.StopPlugin)
		protected.POST("/plugins/:name/restart", handlerConsole.RestartPlugin)
		protected.GET("/plugins/:name/config", handlerConsole.GetPluginConfig)
		protected.PUT("/plugins/:name/config", handlerConsole.SetPluginConfig)
		protected.GET("/plugins/:name/routes", handlerConsole.GetPluginRoutes)
		protected.POST("/plugins/shutdown", handlerConsole.ShutdownPlugins)
	}
}
