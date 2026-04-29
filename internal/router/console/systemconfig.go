package console

import (
	"github.com/gin-gonic/gin"

	"openolah/internal/handlers"
	"openolah/internal/middleware"
	"openolah/internal/router"
)

type SystemConfigRouter struct{}

func NewSystemConfigRouter() *SystemConfigRouter {
	return &SystemConfigRouter{}
}

func (r *SystemConfigRouter) Register(engine *gin.Engine, deps *router.Dependencies) {
	gvConsoleStorage := router.GroupVersion{
		Group:   "console.api.halo.run",
		Version: "v1alpha1",
	}

	protected := engine.Group(gvConsoleStorage.Path())
	protected.Use(middleware.AuthMiddleware())
	{
		protected.GET("/systemconfigs/:group", handlers.SystemConfigByGroup)
		protected.PUT("/systemconfigs/:group", handlers.UpdateSystemConfigByGroup)
	}
}
