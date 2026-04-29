package console

import (
	"github.com/gin-gonic/gin"

	"openolah/internal/handlers"
	"openolah/internal/middleware"
	"openolah/internal/router"
)

type SettingRouter struct{}

func NewSettingRouter() *SettingRouter {
	return &SettingRouter{}
}

func (r *SettingRouter) Register(engine *gin.Engine, deps *router.Dependencies) {
	protected := engine.Group(router.GroupVersionConsole.Path())
	protected.Use(middleware.AuthMiddleware())
	{
		protected.GET("/settings", handlers.ListSettings)
		protected.GET("/settings/:key", handlers.GetSetting)
		protected.POST("/settings", handlers.SaveSetting)
		protected.POST("/settings/batch", handlers.SaveSettingsBatch)
		protected.DELETE("/settings/:key", handlers.DeleteSetting)
		protected.GET("/settings/seo", handlers.GetSEOSettings)
		protected.POST("/settings/seo", handlers.SaveSEOSettings)
	}
}
