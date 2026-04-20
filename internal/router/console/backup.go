package console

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
	protected := engine.Group(router.GroupVersionConsole.Path())
	protected.Use(middleware.AuthMiddleware())
	{
		protected.GET("/backups", handlers.ListBackups)
		protected.POST("/backups", handlers.CreateBackup)
		protected.GET("/backups/:filename", handlers.DownloadBackup)
		protected.POST("/backups/restore", handlers.RestoreBackup)
		protected.DELETE("/backups/:filename", handlers.DeleteBackup)
	}
}
