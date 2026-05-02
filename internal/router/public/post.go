package public

import (
	"github.com/gin-gonic/gin"

	"openolah/internal/handler/public"
	"openolah/internal/router"
	"openolah/internal/service"
)

type PostRouter struct{}

func NewPostRouter() *PostRouter {
	return &PostRouter{}
}

func (r *PostRouter) Register(engine *gin.Engine, deps *router.Dependencies) {
	categoryService := service.NewCategoryService(deps.ExtClient)
	categoryHandler := public.NewCategoryHandler(categoryService)

	publicGroup := engine.Group(router.GroupVersionPublic.Path())
	{
		publicGroup.GET("/posts", public.ListPublicPosts)
		publicGroup.GET("/posts/:id", public.GetPublicPost)
		publicGroup.GET("/categories", categoryHandler.ListCategories)
		publicGroup.GET("/tags", public.ListPublicTags)
		publicGroup.GET("/categories/:id/posts", public.ListPublicPostsByCategory)
		publicGroup.GET("/tags/:id/posts", public.ListPublicPostsByTag)
	}
}
