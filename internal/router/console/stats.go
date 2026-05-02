package console

import (
	"github.com/gin-gonic/gin"

	"openolah/internal/handler/console"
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
		protected.GET("/stats", console.GetStats)
		protected.GET("/stats/dashboard", console.GetDashboardStats)
		protected.GET("/stats/posts", console.GetPostStats)
		protected.GET("/stats/comments", console.GetCommentStats)
		protected.GET("/stats/users", console.GetUserStats)
		protected.GET("/stats/visits", console.GetVisitStats)
		protected.GET("/stats/recent-posts", console.GetRecentPosts)
		protected.GET("/stats/pending-comments", console.GetPendingComments)
	}
}
