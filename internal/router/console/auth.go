package console

import (
	"github.com/gin-gonic/gin"

	handler "openolah/internal/handler/console"
	"openolah/internal/router"
)

type AuthRouter struct{}

func NewAuthRouter() *AuthRouter {
	return &AuthRouter{}
}

func (r *AuthRouter) Register(engine *gin.Engine, deps *router.Dependencies) {
	console := engine.Group(router.GroupVersionConsole.Path())
	{
		console.POST("/register", handler.Register)
		console.POST("/login", handler.Login)
	}
}
