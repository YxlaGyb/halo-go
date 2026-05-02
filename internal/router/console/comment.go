package console

import (
	"github.com/gin-gonic/gin"

	"openolah/internal/handler/console"
	"openolah/internal/middleware"
	"openolah/internal/router"
)

type CommentRouter struct{}

func NewCommentRouter() *CommentRouter {
	return &CommentRouter{}
}

func (r *CommentRouter) Register(engine *gin.Engine, deps *router.Dependencies) {
	protected := engine.Group(router.GroupVersionConsole.Path())
	protected.Use(middleware.AuthMiddleware())
	{
		protected.GET("/comments", console.ListComments)
		protected.GET("/comments/:id", console.GetComment)
		protected.POST("/comments", console.CreateComment)
		protected.PUT("/comments/:id", console.UpdateComment)
		protected.DELETE("/comments/:id", console.DeleteComment)
		protected.POST("/comments/:id/reply", console.CreateReply)
	}
}
