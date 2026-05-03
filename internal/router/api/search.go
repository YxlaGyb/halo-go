package api

import (
	"github.com/gin-gonic/gin"

	handlerAPI "openolah/internal/handler/api"
	"openolah/internal/router"
)

type SearchRouter struct{}

func NewSearchRouter() *SearchRouter {
	return &SearchRouter{}
}

func (r *SearchRouter) Register(engine *gin.Engine, deps *router.Dependencies) {
	apiGroup := engine.Group(router.GroupVersionAPI.Path())
	apiGroup.POST("/indices/-/search", func(c *gin.Context) {
		handlerAPI.SearchPosts(c, deps.SearchEngine)
	})

	consoleGroup := engine.Group(router.GroupVersionConsole.Path())
	consoleGroup.POST("/indices/-/rebuild", func(c *gin.Context) {
		handlerAPI.RebuildIndices(c, deps.SearchEngine, deps.ExtClient)
	})
}
