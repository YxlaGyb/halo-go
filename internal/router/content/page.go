package content

import (
	"github.com/gin-gonic/gin"

	"openolah/internal/handlers"
	"openolah/internal/router"
)

type PageRouter struct{}

func NewPageRouter() *PageRouter {
	return &PageRouter{}
}

func (r *PageRouter) Register(engine *gin.Engine, deps *router.Dependencies) {
	content := engine.Group(router.GroupVersionContent.Path())
	{
		content.GET("/singlepages", handlers.ListPages)
		content.POST("/singlepages", handlers.CreatePage)
		content.GET("/singlepages/:name", handlers.GetPage)
		content.PUT("/singlepages/:name", handlers.UpdatePage)
		content.PATCH("/singlepages/:name", handlers.PatchPage)
		content.DELETE("/singlepages/:name", handlers.DeletePage)
	}
}
