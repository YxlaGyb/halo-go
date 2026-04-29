package console

import (
	"github.com/gin-gonic/gin"

	"openolah/internal/handlers"
	"openolah/internal/middleware"
	"openolah/internal/router"
)

type AuthProviderRouter struct{}

func NewAuthProviderRouter() *AuthProviderRouter {
	return &AuthProviderRouter{}
}

func (r *AuthProviderRouter) Register(engine *gin.Engine, deps *router.Dependencies) {
	protected := engine.Group(router.GroupVersionConsole.Path())
	protected.Use(middleware.AuthMiddleware())
	{
		protected.GET("/auth-providers", handlers.ListAuthProviders)
		protected.GET("/auth-providers/:name", handlers.GetAuthProvider)
		protected.POST("/auth-providers", handlers.CreateAuthProvider)
		protected.PUT("/auth-providers/:name", handlers.UpdateAuthProvider)
		protected.DELETE("/auth-providers/:name", handlers.DeleteAuthProvider)
		protected.PUT("/auth-providers/:name/enable", handlers.EnableAuthProvider)
		protected.PUT("/auth-providers/:name/disable", handlers.DisableAuthProvider)
	}
}
