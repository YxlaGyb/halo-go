package api

import (
	"github.com/gin-gonic/gin"

	"openolah/internal/handlers"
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
		api.GET("/roles", handlers.ListRoles)
		api.GET("/roles/:name", handlers.GetRole)
		api.GET("/menus", handlers.ListMenus)
		api.POST("/menus", handlers.CreateMenu)
		api.GET("/menus/:name", handlers.GetMenu)
		api.PUT("/menus/:name", handlers.UpdateMenu)
		api.DELETE("/menus/:name", handlers.DeleteMenu)
	}
}
