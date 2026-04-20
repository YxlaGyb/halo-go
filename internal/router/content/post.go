package content

import (
	"github.com/gin-gonic/gin"

	"openolah/internal/handlers"
	"openolah/internal/router"
)

type PostRouter struct{}

func NewPostRouter() *PostRouter {
	return &PostRouter{}
}

func (r *PostRouter) Register(engine *gin.Engine, deps *router.Dependencies) {
	content := engine.Group(router.GroupVersionContent.Path())
	{
		content.GET("/posts", handlers.ListPosts)
		content.POST("/posts", handlers.CreatePost)
		content.GET("/posts/:name", handlers.GetPost)
		content.PUT("/posts/:name", handlers.UpdatePost)
		content.PATCH("/posts/:name", handlers.PatchPost)
		content.DELETE("/posts/:name", handlers.DeletePost)
		content.PUT("/posts/:name/publish", handlers.PublishPost)
		content.PUT("/posts/:name/unpublish", handlers.UnpublishPost)
		content.GET("/posts/:name/head-content", handlers.GetPostHeadContent)
	}
}
