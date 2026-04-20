package console

import (
	"github.com/gin-gonic/gin"

	"openolah/internal/handlers"
	"openolah/internal/middleware"
	"openolah/internal/router"
)

type ExtensionRouter struct{}

func NewExtensionRouter() *ExtensionRouter {
	return &ExtensionRouter{}
}

func (r *ExtensionRouter) Register(engine *gin.Engine, deps *router.Dependencies) {
	protected := engine.Group(router.GroupVersionConsole.Path())
	protected.Use(middleware.AuthMiddleware())
	{
		protected.GET("/rolebindings", handlers.ListRoleBindings)
		protected.GET("/rolebindings/:name", handlers.GetRoleBinding)
		protected.POST("/rolebindings", handlers.CreateRoleBinding)
		protected.PUT("/rolebindings/:name", handlers.UpdateRoleBinding)
		protected.DELETE("/rolebindings/:name", handlers.DeleteRoleBinding)

		protected.GET("/configmaps", handlers.ListConfigMaps)
		protected.GET("/configmaps/:name", handlers.GetConfigMap)
		protected.POST("/configmaps", handlers.CreateConfigMap)
		protected.PUT("/configmaps/:name", handlers.UpdateConfigMap)
		protected.DELETE("/configmaps/:name", handlers.DeleteConfigMap)

		protected.GET("/secrets", handlers.ListSecrets)
		protected.GET("/secrets/:name", handlers.GetSecret)
		protected.POST("/secrets", handlers.CreateSecret)
		protected.PUT("/secrets/:name", handlers.UpdateSecret)
		protected.DELETE("/secrets/:name", handlers.DeleteSecret)

		protected.GET("/annotationsettings", handlers.ListAnnotationSettings)
		protected.GET("/annotationsettings/:name", handlers.GetAnnotationSetting)
		protected.POST("/annotationsettings", handlers.CreateAnnotationSetting)
		protected.PUT("/annotationsettings/:name", handlers.UpdateAnnotationSetting)
		protected.DELETE("/annotationsettings/:name", handlers.DeleteAnnotationSetting)

		protected.GET("/counters", handlers.ListCounters)
		protected.GET("/counters/:name", handlers.GetCounter)
		protected.POST("/counters", handlers.CreateCounter)
		protected.PUT("/counters/:name", handlers.UpdateCounter)
		protected.DELETE("/counters/:name", handlers.DeleteCounter)
	}
}
