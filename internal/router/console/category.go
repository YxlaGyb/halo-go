package console

import (
	"github.com/gin-gonic/gin"

	"openolah/internal/handler/console"
	"openolah/internal/middleware"
	"openolah/internal/router"
	"openolah/internal/service"
)

type CategoryRouter struct{}

func NewCategoryRouter() *CategoryRouter {
	return &CategoryRouter{}
}

func (r *CategoryRouter) Register(engine *gin.Engine, deps *router.Dependencies) {
	categoryService := service.NewCategoryService(deps.ExtClient)
	categoryHandler := console.NewCategoryHandler(categoryService)

	protected := engine.Group(router.GroupVersionConsole.Path())
	protected.Use(middleware.AuthMiddleware())
	{
		protected.GET("/categories", categoryHandler.ListCategories)
		protected.POST("/categories", categoryHandler.CreateCategory)
		protected.GET("/categories/:id", categoryHandler.GetCategory)
		protected.PUT("/categories/:id", categoryHandler.UpdateCategory)
		protected.DELETE("/categories/:id", categoryHandler.DeleteCategory)
	}
}
