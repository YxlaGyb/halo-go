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
		content.GET("/posts/:id", handlers.GetPost)
		content.PUT("/posts/:id", handlers.UpdatePostContentApi)
		content.PATCH("/posts/:id", handlers.PatchPost)
		content.DELETE("/posts/:id", handlers.DeletePost)
		content.PUT("/posts/:id/publish", handlers.PublishPost)
		content.PUT("/posts/:id/unpublish", handlers.UnpublishPost)
		content.GET("/posts/:id/head-content", handlers.GetPostHeadContent)
	}
}
