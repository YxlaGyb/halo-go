package console

import (
	"github.com/gin-gonic/gin"

	"openolah/internal/handlers"
	"openolah/internal/middleware"
	"openolah/internal/router"
)

type TagRouter struct{}

func NewTagRouter() *TagRouter {
	return &TagRouter{}
}

func (r *TagRouter) Register(engine *gin.Engine, deps *router.Dependencies) {
	protected := engine.Group(router.GroupVersionConsole.Path())
	protected.Use(middleware.AuthMiddleware())
	{
		protected.GET("/tags", handlers.ListTags)
		protected.POST("/tags", handlers.CreateTag)
		protected.GET("/tags/:id", handlers.GetTag)
		protected.PUT("/tags/:id", handlers.UpdateTag)
		protected.DELETE("/tags/:id", handlers.DeleteTag)
	}
}
