package console

import (
	"github.com/gin-gonic/gin"

	"openolah/internal/handlers"
	"openolah/internal/middleware"
	"openolah/internal/router"
)

type RoleRouter struct{}

func NewRoleRouter() *RoleRouter {
	return &RoleRouter{}
}

func (r *RoleRouter) Register(engine *gin.Engine, deps *router.Dependencies) {
	protected := engine.Group(router.GroupVersionConsole.Path())
	protected.Use(middleware.AuthMiddleware())
	{
		protected.GET("/roles", handlers.ListRoles)
		protected.POST("/roles", handlers.CreateRole)
		protected.GET("/roles/:id", handlers.GetRole)
		protected.PUT("/roles/:id", handlers.UpdateRole)
		protected.DELETE("/roles/:id", handlers.DeleteRole)
	}
}
