package console

import (
	"github.com/gin-gonic/gin"

	handlerConsole "openolah/internal/handler/console"
	"openolah/internal/middleware"
	"openolah/internal/router"
)

type SystemConfigRouter struct{}

func NewSystemConfigRouter() *SystemConfigRouter {
	return &SystemConfigRouter{}
}

func (r *SystemConfigRouter) Register(engine *gin.Engine, deps *router.Dependencies) {
	consoleGroup := engine.Group(router.GroupVersionConsole.Path())
	protected := consoleGroup.Group("")
	protected.Use(middleware.AuthMiddleware())
	{
		protected.GET("/systemconfigs/:group", handlerConsole.SystemConfigByGroup)
		protected.PUT("/systemconfigs/:group", handlerConsole.UpdateSystemConfigByGroup)
	}
}
