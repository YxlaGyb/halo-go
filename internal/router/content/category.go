package content

import (
	"github.com/gin-gonic/gin"

	"openolah/internal/handlers"
	"openolah/internal/router"
)

type CategoryRouter struct{}

func NewCategoryRouter() *CategoryRouter {
	return &CategoryRouter{}
}

func (r *CategoryRouter) Register(engine *gin.Engine, deps *router.Dependencies) {
	content := engine.Group(router.GroupVersionContent.Path())
	{
		content.GET("/categories", handlers.ListCategories)
		content.POST("/categories", handlers.CreateCategory)
		content.GET("/categories/:name", handlers.GetCategory)
		content.PUT("/categories/:name", handlers.UpdateCategory)
		content.DELETE("/categories/:name", handlers.DeleteCategory)
	}
}
