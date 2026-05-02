package console

import (
	"github.com/gin-gonic/gin"

	"openolah/internal/handler/console"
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
		protected.GET("/settings", console.ListSettings)
		protected.GET("/settings/:key", console.GetSetting)
		protected.POST("/settings", console.SaveSetting)
		protected.POST("/settings/batch", console.SaveSettingsBatch)
		protected.DELETE("/settings/:key", console.DeleteSetting)
		protected.GET("/settings/seo", console.GetSEOSettings)
		protected.POST("/settings/seo", console.SaveSEOSettings)
	}
}
