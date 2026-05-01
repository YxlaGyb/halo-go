package api

import (
	"github.com/gin-gonic/gin"

	"openolah/internal/handlers"
	"openolah/internal/router"
)

type SearchRouter struct{}

func NewSearchRouter() *SearchRouter {
	return &SearchRouter{}
}

func (r *SearchRouter) Register(engine *gin.Engine, deps *router.Dependencies) {
	api := engine.Group(router.GroupVersionAPI.Path())
	api.POST("/indices/-/search", func(c *gin.Context) {
		handlers.SearchPosts(c, deps.ExtClient)
	})
}
