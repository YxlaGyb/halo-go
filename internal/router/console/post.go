package console

import (
	"github.com/gin-gonic/gin"

	handlerConsole "openolah/internal/handler/console"
	"openolah/internal/middleware"
	"openolah/internal/router"
)

type PostRouter struct{}

func NewPostRouter() *PostRouter {
	return &PostRouter{}
}

func (r *PostRouter) Register(engine *gin.Engine, deps *router.Dependencies) {
	console := engine.Group(router.GroupVersionConsole.Path())

	public := console.Group("")
	{
		public.GET("/posts", handlerConsole.ListPosts)
	}

	protected := console.Group("")
	protected.Use(middleware.AuthMiddleware())
	{
		protected.POST("/posts", handlerConsole.CreatePost)
		protected.GET("/posts/:id", handlerConsole.GetPost)
		protected.PUT("/posts/:id", handlerConsole.UpdatePost)
		protected.PATCH("/posts/:id", handlerConsole.PatchPost)
		protected.DELETE("/posts/:id", handlerConsole.DeletePost)
		protected.PUT("/posts/:id/recycle", handlerConsole.RecyclePost)
		protected.PUT("/posts/:id/publish", handlerConsole.PublishPost)
		protected.PUT("/posts/:id/unpublish", handlerConsole.UnpublishPost)
		protected.GET("/posts/:id/head-content", handlerConsole.GetPostHeadContent)
		protected.GET("/posts/:id/release-content", handlerConsole.GetPostReleaseContent)
		protected.PUT("/posts/:id/content", handlerConsole.UpdatePostContent)
		protected.GET("/posts/:id/snapshot", handlerConsole.ListPostSnapshots)
	}
}
