package console

import (
	"github.com/gin-gonic/gin"

	"openolah/internal/handler/console"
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
		protected.GET("/attachments", console.ListAttachments)
		protected.POST("/attachments/upload", console.UploadAttachment)
		protected.POST("/attachments/-/upload-from-url", console.ExternalTransferAttachment)
		protected.GET("/attachments/:name", console.GetAttachment)
		protected.PUT("/attachments/:name", console.UpdateAttachment)
		protected.DELETE("/attachments/:name", console.DeleteAttachment)
	}
}
