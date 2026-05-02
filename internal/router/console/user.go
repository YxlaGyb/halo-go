package console

import (
	"github.com/gin-gonic/gin"

	handlerConsole "openolah/internal/handler/console"
	"openolah/internal/middleware"
	"openolah/internal/router"
)

type UserRouter struct{}

func NewUserRouter() *UserRouter {
	return &UserRouter{}
}

func (r *UserRouter) Register(engine *gin.Engine, deps *router.Dependencies) {
	protected := engine.Group(router.GroupVersionConsole.Path())
	protected.Use(middleware.AuthMiddleware())
	{
		protected.GET("/users", handlerConsole.ListUsers)
		protected.POST("/users", handlerConsole.CreateUser)
		protected.GET("/users/-", handlerConsole.GetCurrentUser)
		protected.GET("/users/-/permissions", handlerConsole.GetUserPermissions)
		protected.POST("/users/-/avatar", handlerConsole.UploadUserAvatar)
		protected.DELETE("/users/-/avatar", handlerConsole.DeleteUserAvatar)
		protected.GET("/users/:id", handlerConsole.GetUser)
		protected.PUT("/users/:id", handlerConsole.UpdateUser)
		protected.DELETE("/users/:id", handlerConsole.DeleteUser)
		protected.POST("/users/:id/avatar", handlerConsole.UploadUserAvatar)
		protected.DELETE("/users/:id/avatar", handlerConsole.DeleteUserAvatar)
		protected.PUT("/users/:id/password", handlerConsole.UpdatePassword)
	}
}
