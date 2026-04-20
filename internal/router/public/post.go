package public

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
	public := engine.Group(router.GroupVersionPublic.Path())
	{
		public.GET("/posts", handlers.ListPublicPosts)
		public.GET("/posts/:id", handlers.GetPublicPost)
		public.GET("/categories", handlers.ListPublicCategories)
		public.GET("/tags", handlers.ListPublicTags)
		public.GET("/categories/:id/posts", handlers.ListPublicPostsByCategory)
		public.GET("/tags/:id/posts", handlers.ListPublicPostsByTag)
	}
}
