package migration

import (
	"github.com/gin-gonic/gin"

	"openolah/internal/handler/console"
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
		protected.POST("/backups", console.CreateBackup)
		protected.GET("/backups", console.ListBackups)
		protected.GET("/backups/:name", console.GetBackup)
		protected.GET("/backups/:name/download", console.DownloadBackup)
		protected.DELETE("/backups/:name", console.DeleteBackup)
		protected.POST("/restorations", console.RestoreBackup)
	}

	gvConsoleAPI := router.GroupVersion{
		Group:   "console.api.migration.halo.run",
		Version: "v1alpha1",
	}

	consoleAPI := engine.Group(gvConsoleAPI.Path())
	consoleAPI.Use(middleware.AuthMiddleware())
	{
		consoleAPI.GET("/backups/:name/files/:filename", console.DownloadBackupByName)
		consoleAPI.POST("/restorations", console.RestoreBackupByUpload)
		consoleAPI.GET("/backup-files", console.ListBackupFiles)
	}
}
