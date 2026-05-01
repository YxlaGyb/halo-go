package uc

import (
	"github.com/gin-gonic/gin"

	"openolah/internal/handlers"
	"openolah/internal/middleware"
	"openolah/internal/router"
)

type StorageRouter struct{}

func NewStorageRouter() *StorageRouter {
	return &StorageRouter{}
}

func (r *StorageRouter) Register(engine *gin.Engine, deps *router.Dependencies) {
	storage := engine.Group(router.GroupVersionStorage.Path())
	storage.Use(middleware.AuthMiddleware())
	{
		storage.GET("/policies", handlers.ListPolicies)
		storage.GET("/policies/:name", handlers.GetPolicy)
		storage.POST("/policies", handlers.CreatePolicy)
		storage.PUT("/policies/:name", handlers.UpdatePolicy)
		storage.PATCH("/policies/:name", handlers.PatchPolicy)
		storage.DELETE("/policies/:name", handlers.DeletePolicy)
		storage.GET("/policytemplates", handlers.ListPolicyTemplates)
		storage.GET("/policytemplates/:name", handlers.GetPolicyTemplate)
		storage.GET("/attachments", handlers.ListAttachments)
		storage.GET("/attachments/:name", handlers.GetAttachment)
		storage.PUT("/attachments/:name", handlers.UpdateAttachment)
		storage.DELETE("/attachments/:name", handlers.DeleteAttachment)
		storage.GET("/groups", handlers.ListGroups)
		storage.GET("/groups/:name", handlers.GetGroup)
		storage.POST("/groups", handlers.CreateGroup)
		storage.PUT("/groups/:name", handlers.UpdateGroup)
		storage.DELETE("/groups/:name", handlers.DeleteGroup)
	}

	consoleStorage := engine.Group(router.GroupVersionConsoleStorage.Path())
	consoleStorage.Use(middleware.AuthMiddleware())
	{
		consoleStorage.GET("/policies/:name/configs/:group", handlers.GetPolicyConfig)
		consoleStorage.PUT("/policies/:name/configs/:group", handlers.UpdatePolicyConfig)
		consoleStorage.POST("/attachments/-/upload", handlers.UploadAttachment)
		consoleStorage.POST("/attachments/-/upload-from-url", handlers.ExternalTransferAttachment)
	}

	// Public API storage endpoints (no auth required)
	apiStorage := engine.Group(router.GroupVersionAPIStorage.Path())
	{
		apiStorage.GET("/thumbnails/-/via-uri", handlers.GetThumbnailViaURI)
	}
}
