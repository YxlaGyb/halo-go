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
		content.GET("/singlepages/:id", handlers.GetPage)
		content.GET("/singlepages/:id/content", handlers.GetPageSnapshotContent)
		content.PUT("/singlepages/:id", handlers.UpdatePageFull)
		content.PATCH("/singlepages/:id", handlers.PatchPage)
		content.DELETE("/singlepages/:id", handlers.DeletePage)
	}
}
