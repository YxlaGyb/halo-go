package content

import (
	"github.com/gin-gonic/gin"

	handler "openolah/internal/handler/content"
	"openolah/internal/router"
	"openolah/internal/service"
)

type CategoryRouter struct{}

func NewCategoryRouter() *CategoryRouter {
	return &CategoryRouter{}
}

func (r *CategoryRouter) Register(engine *gin.Engine, deps *router.Dependencies) {
	categoryService := service.NewCategoryService(deps.ExtClient)
	categoryHandler := handler.NewCategoryHandler(categoryService)

	content := engine.Group(router.GroupVersionContent.Path())
	{
		content.GET("/categories", categoryHandler.ListCategories)
		content.POST("/categories", categoryHandler.CreateCategory)
		content.GET("/categories/:name", categoryHandler.GetCategory)
		content.PUT("/categories/:name", categoryHandler.UpdateCategory)
		content.DELETE("/categories/:name", categoryHandler.DeleteCategory)
	}
}
