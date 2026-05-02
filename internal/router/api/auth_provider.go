package api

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
	auth := engine.Group(router.GroupVersionAuth.Path())
	auth.Use(middleware.AuthMiddleware())
	{
		auth.GET("/authproviders", console.ListAuthProviders)
		auth.GET("/authproviders/:name", console.GetAuthProvider)
	}
}
