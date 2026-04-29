package console

import (
	"github.com/gin-gonic/gin"

	"openolah/internal/handlers"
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
		protected.GET("/users", handlers.ListUsers)
		protected.POST("/users", handlers.CreateUser)
		protected.GET("/users/-", handlers.GetCurrentUser)
		protected.GET("/users/-/permissions", handlers.GetUserPermissions)
		protected.GET("/users/:id", handlers.GetUser)
		protected.PUT("/users/:id", handlers.UpdateUser)
		protected.DELETE("/users/:id", handlers.DeleteUser)
		protected.PUT("/users/:id/password", handlers.UpdatePassword)
	}
}
