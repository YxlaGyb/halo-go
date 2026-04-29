package console

import (
	"github.com/gin-gonic/gin"

	"openolah/internal/handlers"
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
		public.GET("/posts", handlers.ListPosts)
	}

	protected := console.Group("")
	protected.Use(middleware.AuthMiddleware())
	{
		protected.POST("/posts", handlers.CreatePost)
		protected.GET("/posts/:id", handlers.GetPost)
		protected.PUT("/posts/:id", handlers.UpdatePost)
		protected.PATCH("/posts/:id", handlers.PatchPost)
		protected.DELETE("/posts/:id", handlers.DeletePost)
		protected.PUT("/posts/:id/recycle", handlers.RecyclePost)
		protected.PUT("/posts/:id/publish", handlers.PublishPost)
		protected.PUT("/posts/:id/unpublish", handlers.UnpublishPost)
		protected.GET("/posts/:id/head-content", handlers.GetPostHeadContent)
		protected.GET("/posts/:id/release-content", handlers.GetPostReleaseContent)
		protected.PUT("/posts/:id/content", handlers.UpdatePostContent)
		protected.GET("/posts/:id/snapshot", handlers.ListPostSnapshots)
	}
}
