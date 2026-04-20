package content

import (
	"github.com/gin-gonic/gin"

	"openolah/internal/handlers"
	"openolah/internal/router"
)

type TagRouter struct{}

func NewTagRouter() *TagRouter {
	return &TagRouter{}
}

func (r *TagRouter) Register(engine *gin.Engine, deps *router.Dependencies) {
	content := engine.Group(router.GroupVersionContent.Path())
	{
		content.GET("/tags", handlers.ListTags)
		content.GET("/tags/:name", handlers.GetTag)
	}
}
