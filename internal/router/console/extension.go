package console

import (
	"github.com/gin-gonic/gin"

	handlerConsole "openolah/internal/handler/console"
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
		protected.GET("/rolebindings", handlerConsole.ListRoleBindings)
		protected.GET("/rolebindings/:name", handlerConsole.GetRoleBinding)
		protected.POST("/rolebindings", handlerConsole.CreateRoleBinding)
		protected.PUT("/rolebindings/:name", handlerConsole.UpdateRoleBinding)
		protected.DELETE("/rolebindings/:name", handlerConsole.DeleteRoleBinding)

		protected.GET("/configmaps", handlerConsole.ListConfigMaps)
		protected.GET("/configmaps/:name", handlerConsole.GetConfigMap)
		protected.POST("/configmaps", handlerConsole.CreateConfigMap)
		protected.PUT("/configmaps/:name", handlerConsole.UpdateConfigMap)
		protected.DELETE("/configmaps/:name", handlerConsole.DeleteConfigMap)

		protected.GET("/secrets", handlerConsole.ListSecrets)
		protected.GET("/secrets/:name", handlerConsole.GetSecret)
		protected.POST("/secrets", handlerConsole.CreateSecret)
		protected.PUT("/secrets/:name", handlerConsole.UpdateSecret)
		protected.DELETE("/secrets/:name", handlerConsole.DeleteSecret)

		protected.GET("/annotationsettings", handlerConsole.ListAnnotationSettings)
		protected.GET("/annotationsettings/:name", handlerConsole.GetAnnotationSetting)
		protected.POST("/annotationsettings", handlerConsole.CreateAnnotationSetting)
		protected.PUT("/annotationsettings/:name", handlerConsole.UpdateAnnotationSetting)
		protected.DELETE("/annotationsettings/:name", handlerConsole.DeleteAnnotationSetting)

		protected.GET("/counters", handlerConsole.ListCounters)
		protected.GET("/counters/:name", handlerConsole.GetCounter)
		protected.POST("/counters", handlerConsole.CreateCounter)
		protected.PUT("/counters/:name", handlerConsole.UpdateCounter)
		protected.DELETE("/counters/:name", handlerConsole.DeleteCounter)
	}
}
