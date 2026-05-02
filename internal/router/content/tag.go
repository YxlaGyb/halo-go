package content

import (
	"github.com/gin-gonic/gin"

	"openolah/internal/handler/content"
	"openolah/internal/router"
)

type TagRouter struct{}

func NewTagRouter() *TagRouter {
	return &TagRouter{}
}

func (r *TagRouter) Register(engine *gin.Engine, deps *router.Dependencies) {
	contentGroup := engine.Group(router.GroupVersionContent.Path())
	{
		contentGroup.GET("/tags", content.ListTags)
		contentGroup.POST("/tags", content.CreateTag)
		contentGroup.GET("/tags/:name", content.GetTag)
		contentGroup.PUT("/tags/:name", content.UpdateTag)
		contentGroup.DELETE("/tags/:name", content.DeleteTag)
	}
}
