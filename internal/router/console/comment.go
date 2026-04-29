package console

import (
	"github.com/gin-gonic/gin"

	"openolah/internal/handlers"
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
		protected.GET("/comments", handlers.ListComments)
		protected.GET("/comments/:id", handlers.GetComment)
		protected.POST("/comments", handlers.CreateComment)
		protected.PUT("/comments/:id", handlers.UpdateComment)
		protected.DELETE("/comments/:id", handlers.DeleteComment)
		protected.POST("/comments/:id/reply", handlers.CreateReply)
	}
}
