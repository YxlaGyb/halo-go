package console

import (
	"github.com/gin-gonic/gin"

	"openolah/internal/handlers"
	"openolah/internal/router"
)

type AuthRouter struct{}

func NewAuthRouter() *AuthRouter {
	return &AuthRouter{}
}

func (r *AuthRouter) Register(engine *gin.Engine, deps *router.Dependencies) {
	console := engine.Group(router.GroupVersionConsole.Path())
	{
		console.POST("/register", handlers.Register)
		console.POST("/login", handlers.Login)
	}
}
