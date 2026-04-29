package migration

import (
	"github.com/gin-gonic/gin"

	"openolah/internal/handlers"
	"openolah/internal/middleware"
	"openolah/internal/router"
)

type BackupRouter struct{}

func NewBackupRouter() *BackupRouter {
	return &BackupRouter{}
}

func (r *BackupRouter) Register(engine *gin.Engine, deps *router.Dependencies) {
	gvMigration := router.GroupVersion{
		Group:   "migration.halo.run",
		Version: "v1alpha1",
	}

	protected := engine.Group(gvMigration.Path())
	protected.Use(middleware.AuthMiddleware())
	{
		protected.GET("/backups", handlers.ListBackups)
		protected.POST("/backups", handlers.CreateBackup)
		protected.GET("/backups/:filename", handlers.DownloadBackup)
		protected.DELETE("/backups/:filename", handlers.DeleteBackup)
	}
}
