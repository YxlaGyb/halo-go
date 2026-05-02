package content

import (
	"github.com/gin-gonic/gin"

	handlerConsole "openolah/internal/handler/console"
	"openolah/internal/router"
)

type PostRouter struct{}

func NewPostRouter() *PostRouter {
	return &PostRouter{}
}

func (r *PostRouter) Register(engine *gin.Engine, deps *router.Dependencies) {
	content := engine.Group(router.GroupVersionContent.Path())
	{
		content.GET("/posts", handlerConsole.ListPosts)
		content.POST("/posts", handlerConsole.CreatePost)
		content.GET("/posts/:id", handlerConsole.GetPost)
		content.PUT("/posts/:id", handlerConsole.UpdatePostContentApi)
		content.PATCH("/posts/:id", handlerConsole.PatchPost)
		content.DELETE("/posts/:id", handlerConsole.DeletePost)
		content.PUT("/posts/:id/publish", handlerConsole.PublishPost)
		content.PUT("/posts/:id/unpublish", handlerConsole.UnpublishPost)
		content.GET("/posts/:id/head-content", handlerConsole.GetPostHeadContent)
	}
}
