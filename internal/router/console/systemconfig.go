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
	// console.api.halo.run group (for UI compatibility)
	consoleAPIGroup := engine.Group(router.GroupVersionConsoleAPI.Path())
	protectedAPI := consoleAPIGroup.Group("")
	protectedAPI.Use(middleware.AuthMiddleware())
	{
		protectedAPI.GET("/systemconfigs/:group", handlerConsole.SystemConfigByGroup)
		protectedAPI.PUT("/systemconfigs/:group", handlerConsole.UpdateSystemConfigByGroup)
	}

	// api.console.halo.run group (legacy)
	consoleGroup := engine.Group(router.GroupVersionConsole.Path())
	protected := consoleGroup.Group("")
	protected.Use(middleware.AuthMiddleware())
	{
		protected.GET("/systemconfigs/:group", handlerConsole.SystemConfigByGroup)
		protected.PUT("/systemconfigs/:group", handlerConsole.UpdateSystemConfigByGroup)
	}
}
