package content

import (
	"github.com/gin-gonic/gin"

	handlerContent "openolah/internal/handler/content"
	"openolah/internal/router"
)

type SnapshotRouter struct{}

func NewSnapshotRouter() *SnapshotRouter {
	return &SnapshotRouter{}
}

func (r *SnapshotRouter) Register(engine *gin.Engine, deps *router.Dependencies) {
	contentGroup := engine.Group(router.GroupVersionContent.Path())
	{
		contentGroup.GET("/snapshots/:id", handlerContent.GetSnapshot)
	}
}
