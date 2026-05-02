package console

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
	protected := engine.Group(router.GroupVersionConsole.Path())
	protected.Use(middleware.AuthMiddleware())
	{
		protected.GET("/backups", console.ListBackups)
		protected.POST("/backups", console.CreateBackup)
		protected.GET("/backups/:filename", console.DownloadBackup)
		protected.POST("/backups/restore", console.RestoreBackup)
		protected.DELETE("/backups/:filename", console.DeleteBackup)
	}
}
