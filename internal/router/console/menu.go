package console

import (
	"github.com/gin-gonic/gin"

	"openolah/internal/handlers"
	"openolah/internal/middleware"
	"openolah/internal/router"
)

type MenuRouter struct{}

func NewMenuRouter() *MenuRouter {
	return &MenuRouter{}
}

func (r *MenuRouter) Register(engine *gin.Engine, deps *router.Dependencies) {
	protected := engine.Group(router.GroupVersionConsole.Path())
	protected.Use(middleware.AuthMiddleware())
	{
		protected.GET("/menus", handlers.ListMenus)
		protected.POST("/menus", handlers.CreateMenu)
		protected.GET("/menus/:id", handlers.GetMenu)
		protected.PUT("/menus/:id", handlers.UpdateMenu)
		protected.DELETE("/menus/:id", handlers.DeleteMenu)
		protected.GET("/menus/:id/items", handlers.ListMenuItems)
		protected.POST("/menus/:id/items", handlers.CreateMenuItem)
		protected.PUT("/menus/:id/items/:itemId", handlers.UpdateMenuItem)
		protected.DELETE("/menus/:id/items/:itemId", handlers.DeleteMenuItem)
	}
}
