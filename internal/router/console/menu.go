package console

import (
	"github.com/gin-gonic/gin"

	"openolah/internal/handler/console"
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
		protected.GET("/menus", console.ListMenus)
		protected.POST("/menus", console.CreateMenu)
		protected.GET("/menus/:id", console.GetMenu)
		protected.PUT("/menus/:id", console.UpdateMenu)
		protected.DELETE("/menus/:id", console.DeleteMenu)
		protected.GET("/menus/:id/items", console.ListMenuItems)
		protected.POST("/menus/:id/items", console.CreateMenuItem)
		protected.PUT("/menus/:id/items/:itemId", console.UpdateMenuItem)
		protected.DELETE("/menus/:id/items/:itemId", console.DeleteMenuItem)
	}
}
