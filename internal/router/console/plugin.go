package console

import (
	"github.com/gin-gonic/gin"

	"openolah/internal/handlers"
	"openolah/internal/middleware"
	"openolah/internal/router"
)

type PluginRouter struct{}

func NewPluginRouter() *PluginRouter {
	return &PluginRouter{}
}

func (r *PluginRouter) Register(engine *gin.Engine, deps *router.Dependencies) {
	console := engine.Group(router.GroupVersionConsole.Path())
	
	console.GET("/plugins/-/bundle.js", handlers.GetPluginBundleJS)
	console.GET("/plugins/-/bundle.css", handlers.GetPluginBundleCSS)
	
	protected := console.Group("")
	protected.Use(middleware.AuthMiddleware())
	{
		protected.GET("/plugins", handlers.ListPlugins)
		protected.GET("/plugins/:name", handlers.GetPlugin)
		protected.POST("/plugins/install", handlers.InstallPlugin)
		protected.DELETE("/plugins/:name", handlers.UninstallPlugin)
		protected.POST("/plugins/:name/start", handlers.StartPlugin)
		protected.POST("/plugins/:name/stop", handlers.StopPlugin)
		protected.POST("/plugins/:name/restart", handlers.RestartPlugin)
		protected.GET("/plugins/:name/config", handlers.GetPluginConfig)
		protected.PUT("/plugins/:name/config", handlers.SetPluginConfig)
		protected.GET("/plugins/:name/routes", handlers.GetPluginRoutes)
		protected.POST("/plugins/shutdown", handlers.ShutdownPlugins)
	}
}
