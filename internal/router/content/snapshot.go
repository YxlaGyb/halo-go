package content

import (
	"github.com/gin-gonic/gin"

	"openolah/internal/handlers"
	"openolah/internal/router"
)

type SnapshotRouter struct{}

func NewSnapshotRouter() *SnapshotRouter {
	return &SnapshotRouter{}
}

func (r *SnapshotRouter) Register(engine *gin.Engine, deps *router.Dependencies) {
	content := engine.Group(router.GroupVersionContent.Path())
	{
		content.GET("/snapshots/:id", handlers.GetSnapshot)
	}
}
