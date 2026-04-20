package console

import (
	"github.com/gin-gonic/gin"

	"openolah/internal/handlers"
	"openolah/internal/middleware"
	"openolah/internal/router"
)

type AttachmentRouter struct{}

func NewAttachmentRouter() *AttachmentRouter {
	return &AttachmentRouter{}
}

func (r *AttachmentRouter) Register(engine *gin.Engine, deps *router.Dependencies) {
	protected := engine.Group(router.GroupVersionConsole.Path())
	protected.Use(middleware.AuthMiddleware())
	{
		protected.GET("/attachments", handlers.ListAttachments)
		protected.POST("/attachments/upload", handlers.UploadAttachment)
		protected.POST("/attachments/-/upload-from-url", handlers.ExternalTransferAttachment)
		protected.GET("/attachments/:id", handlers.GetAttachment)
		protected.PUT("/attachments/:id", handlers.UpdateAttachment)
		protected.DELETE("/attachments/:id", handlers.DeleteAttachment)
	}
}
