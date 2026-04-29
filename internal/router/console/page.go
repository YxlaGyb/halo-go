package console

import (
	"github.com/gin-gonic/gin"

	"openolah/internal/handlers"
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
		protected.GET("/singlepages", handlers.ListPages)
		protected.POST("/singlepages", handlers.CreatePage)
		protected.GET("/singlepages/:id", handlers.GetPage)
		protected.PUT("/singlepages/:id", handlers.UpdatePage)
		protected.PATCH("/singlepages/:id", handlers.PatchPage)
		protected.DELETE("/singlepages/:id", handlers.DeletePage)
		protected.PUT("/singlepages/:id/publish", handlers.PublishPage)
		protected.GET("/singlepages/:id/head-content", handlers.GetPageHeadContent)
		protected.GET("/singlepages/:id/release-content", handlers.GetPageReleaseContent)
		protected.GET("/singlepages/:id/content", handlers.GetPageSnapshotContent)
		protected.PUT("/singlepages/:id/content", handlers.UpdatePageContent)
		protected.DELETE("/singlepages/:id/content", handlers.DeletePageContent)
		protected.GET("/singlepages/:id/snapshot", handlers.ListPageSnapshots)
		protected.PUT("/singlepages/:id/revert-content", handlers.RevertPageContent)
	}
}
