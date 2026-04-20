package console

import (
	"github.com/gin-gonic/gin"

	"openolah/internal/handlers"
	"openolah/internal/middleware"
	"openolah/internal/router"
)

type StatsRouter struct{}

func NewStatsRouter() *StatsRouter {
	return &StatsRouter{}
}

func (r *StatsRouter) Register(engine *gin.Engine, deps *router.Dependencies) {
	protected := engine.Group(router.GroupVersionConsole.Path())
	protected.Use(middleware.AuthMiddleware())
	{
		protected.GET("/stats", handlers.GetStats)
		protected.GET("/stats/dashboard", handlers.GetDashboardStats)
		protected.GET("/stats/posts", handlers.GetPostStats)
		protected.GET("/stats/comments", handlers.GetCommentStats)
		protected.GET("/stats/users", handlers.GetUserStats)
		protected.GET("/stats/visits", handlers.GetVisitStats)
		protected.GET("/stats/recent-posts", handlers.GetRecentPosts)
		protected.GET("/stats/pending-comments", handlers.GetPendingComments)
	}
}
