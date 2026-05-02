package content

import (
	"github.com/gin-gonic/gin"

	handlerConsole "openolah/internal/handler/console"
	"openolah/internal/router"
)

type PageRouter struct{}

func NewPageRouter() *PageRouter {
	return &PageRouter{}
}

func (r *PageRouter) Register(engine *gin.Engine, deps *router.Dependencies) {
	content := engine.Group(router.GroupVersionContent.Path())
	{
		content.GET("/singlepages", handlerConsole.ListPages)
		content.POST("/singlepages", handlerConsole.CreatePage)
		content.GET("/singlepages/:id", handlerConsole.GetPage)
		content.GET("/singlepages/:id/content", handlerConsole.GetPageSnapshotContent)
		content.PUT("/singlepages/:id", handlerConsole.UpdatePageFull)
		content.PATCH("/singlepages/:id", handlerConsole.PatchPage)
		content.DELETE("/singlepages/:id", handlerConsole.DeletePage)
	}
}
