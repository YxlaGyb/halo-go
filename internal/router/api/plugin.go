package api

import (
	"github.com/gin-gonic/gin"

	handlerAPI "openolah/internal/handler/api"
	"openolah/internal/middleware"
	"openolah/internal/router"
)

type PluginRouter struct{}

func NewPluginRouter() *PluginRouter {
	return &PluginRouter{}
}

func (r *PluginRouter) Register(engine *gin.Engine, deps *router.Dependencies) {
	pluginGroup := engine.Group(router.GroupVersionPlugin.Path())

	protected := pluginGroup.Group("")
	protected.Use(middleware.AuthMiddleware())
	{
		protected.GET("/plugins", handlerAPI.ListPlugins)
		protected.GET("/plugins/:name", handlerAPI.GetPlugin)
	}
}
