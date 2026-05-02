package console

import (
	"github.com/gin-gonic/gin"

	handlerConsole "openolah/internal/handler/console"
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
		protected.GET("/roles", handlerConsole.ListRoles)
		protected.POST("/roles", handlerConsole.CreateRole)
		protected.GET("/roles/:id", handlerConsole.GetRole)
		protected.PUT("/roles/:id", handlerConsole.UpdateRole)
		protected.DELETE("/roles/:id", handlerConsole.DeleteRole)
	}
}
