package console

import (
	"github.com/gin-gonic/gin"

	handlerConsole "openolah/internal/handler/console"
	"openolah/internal/middleware"
	"openolah/internal/router"
)

type TagRouter struct{}

func NewTagRouter() *TagRouter {
	return &TagRouter{}
}

func (r *TagRouter) Register(engine *gin.Engine, deps *router.Dependencies) {
	consoleGroup := engine.Group(router.GroupVersionConsole.Path())
	protected := consoleGroup.Group("")
	protected.Use(middleware.AuthMiddleware())
	{
		protected.GET("/tags", handlerConsole.ListTags)
		protected.POST("/tags", handlerConsole.CreateTag)
		protected.GET("/tags/:id", handlerConsole.GetTag)
		protected.PUT("/tags/:id", handlerConsole.UpdateTag)
		protected.DELETE("/tags/:id", handlerConsole.DeleteTag)
	}
}
