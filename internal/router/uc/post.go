package uc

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
	ucContent := engine.Group("/apis/uc.api.content.halo.run/v1alpha1")
	ucContent.Use(middleware.AuthMiddleware())
	{
		ucContent.GET("/posts", handlerConsole.ListMyPosts)
		ucContent.POST("/posts", handlerConsole.CreateMyPost)
		ucContent.GET("/posts/:name", handlerConsole.GetMyPost)
		ucContent.PUT("/posts/:name", handlerConsole.UpdateMyPost)
		ucContent.GET("/posts/:name/draft", handlerConsole.GetMyPostDraft)
		ucContent.PUT("/posts/:name/draft", handlerConsole.UpdateMyPostDraft)
		ucContent.PUT("/posts/:name/publish", handlerConsole.PublishMyPost)
		ucContent.PUT("/posts/:name/unpublish", handlerConsole.UnpublishMyPost)
		ucContent.DELETE("/posts/:name/recycle", handlerConsole.RecycleMyPost)
	}
}
