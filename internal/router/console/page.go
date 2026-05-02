package console

import (
	"github.com/gin-gonic/gin"

	handlerConsole "openolah/internal/handler/console"
	"openolah/internal/middleware"
	"openolah/internal/router"
)

type PageRouter struct{}

func NewPageRouter() *PageRouter {
	return &PageRouter{}
}

func (r *PageRouter) Register(engine *gin.Engine, deps *router.Dependencies) {
	protected := engine.Group(router.GroupVersionConsole.Path())
	protected.Use(middleware.AuthMiddleware())
	{
		protected.GET("/singlepages", handlerConsole.ListPages)
		protected.POST("/singlepages", handlerConsole.CreatePage)
		protected.GET("/singlepages/:id", handlerConsole.GetPage)
		protected.PUT("/singlepages/:id", handlerConsole.UpdatePage)
		protected.PATCH("/singlepages/:id", handlerConsole.PatchPage)
		protected.DELETE("/singlepages/:id", handlerConsole.DeletePage)
		protected.PUT("/singlepages/:id/publish", handlerConsole.PublishPage)
		protected.GET("/singlepages/:id/head-content", handlerConsole.GetPageHeadContent)
		protected.GET("/singlepages/:id/release-content", handlerConsole.GetPageReleaseContent)
		protected.GET("/singlepages/:id/content", handlerConsole.GetPageSnapshotContent)
		protected.PUT("/singlepages/:id/content", handlerConsole.UpdatePageContent)
		protected.DELETE("/singlepages/:id/content", handlerConsole.DeletePageContent)
		protected.GET("/singlepages/:id/snapshot", handlerConsole.ListPageSnapshots)
		protected.PUT("/singlepages/:id/revert-content", handlerConsole.RevertPageContent)
	}
}
