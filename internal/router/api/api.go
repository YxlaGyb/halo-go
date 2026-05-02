package api

import (
	"github.com/gin-gonic/gin"

	handlerConsole "openolah/internal/handler/console"
	"openolah/internal/middleware"
	"openolah/internal/router"
)

type APIRouter struct{}

func NewAPIRouter() *APIRouter {
	return &APIRouter{}
}

func (r *APIRouter) Register(engine *gin.Engine, deps *router.Dependencies) {
	api := engine.Group("/api/v1alpha1")
	api.Use(middleware.AuthMiddleware())
	{
		api.GET("/roles", handlerConsole.ListRoles)
		api.GET("/roles/:name", handlerConsole.GetRole)
		api.GET("/menus", handlerConsole.ListMenus)
		api.POST("/menus", handlerConsole.CreateMenu)
		api.GET("/menus/:name", handlerConsole.GetMenu)
		api.PUT("/menus/:name", handlerConsole.UpdateMenu)
		api.DELETE("/menus/:name", handlerConsole.DeleteMenu)
	}
}
