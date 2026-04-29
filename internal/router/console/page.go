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
		protected.GET("/singlepages/:name", handlers.GetPage)
		protected.PUT("/singlepages/:name", handlers.UpdatePage)
		protected.PATCH("/singlepages/:name", handlers.PatchPage)
		protected.DELETE("/singlepages/:name", handlers.DeletePage)
		protected.PUT("/singlepages/:name/publish", handlers.PublishPage)
		protected.GET("/singlepages/:name/head-content", handlers.GetPageHeadContent)
		protected.GET("/singlepages/:name/release-content", handlers.GetPageReleaseContent)
		protected.PUT("/singlepages/:name/content", handlers.UpdatePageContent)
		protected.GET("/singlepages/:name/snapshot", handlers.ListPageSnapshots)
		protected.PUT("/singlepages/:name/revert-content", handlers.RevertPageContent)
	}
}
