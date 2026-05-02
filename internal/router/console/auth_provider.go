package console

import (
	"github.com/gin-gonic/gin"

	"openolah/internal/handler/console"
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
		protected.GET("/auth-providers", console.ListAuthProviders)
		protected.GET("/auth-providers/:name", console.GetAuthProvider)
		protected.POST("/auth-providers", console.CreateAuthProvider)
		protected.PUT("/auth-providers/:name", console.UpdateAuthProvider)
		protected.DELETE("/auth-providers/:name", console.DeleteAuthProvider)
		protected.PUT("/auth-providers/:name/enable", console.EnableAuthProvider)
		protected.PUT("/auth-providers/:name/disable", console.DisableAuthProvider)
	}
}
