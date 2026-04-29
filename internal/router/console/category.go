package console

import (
	"github.com/gin-gonic/gin"

	"openolah/internal/handlers"
	"openolah/internal/middleware"
	"openolah/internal/router"
)

type CategoryRouter struct{}

func NewCategoryRouter() *CategoryRouter {
	return &CategoryRouter{}
}

func (r *CategoryRouter) Register(engine *gin.Engine, deps *router.Dependencies) {
	protected := engine.Group(router.GroupVersionConsole.Path())
	protected.Use(middleware.AuthMiddleware())
	{
		protected.GET("/categories", handlers.ListCategories)
		protected.POST("/categories", handlers.CreateCategory)
		protected.GET("/categories/:id", handlers.GetCategory)
		protected.PUT("/categories/:id", handlers.UpdateCategory)
		protected.DELETE("/categories/:id", handlers.DeleteCategory)
	}
}
