package uc

import (
	"github.com/gin-gonic/gin"

	"openolah/internal/handler/console"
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
		storage.GET("/policies", console.ListPolicies)
		storage.GET("/policies/:name", console.GetPolicy)
		storage.POST("/policies", console.CreatePolicy)
		storage.PUT("/policies/:name", console.UpdatePolicy)
		storage.PATCH("/policies/:name", console.PatchPolicy)
		storage.DELETE("/policies/:name", console.DeletePolicy)
		storage.GET("/policytemplates", console.ListPolicyTemplates)
		storage.GET("/policytemplates/:name", console.GetPolicyTemplate)
		storage.GET("/attachments", console.ListAttachments)
		storage.GET("/attachments/:name", console.GetAttachment)
		storage.PUT("/attachments/:name", console.UpdateAttachment)
		storage.DELETE("/attachments/:name", console.DeleteAttachment)
		storage.GET("/groups", console.ListGroups)
		storage.GET("/groups/:name", console.GetGroup)
		storage.POST("/groups", console.CreateGroup)
		storage.PUT("/groups/:name", console.UpdateGroup)
		storage.DELETE("/groups/:name", console.DeleteGroup)
	}

	consoleStorage := engine.Group(router.GroupVersionConsoleStorage.Path())
	consoleStorage.Use(middleware.AuthMiddleware())
	{
		consoleStorage.GET("/policies/:name/configs/:group", console.GetPolicyConfig)
		consoleStorage.PUT("/policies/:name/configs/:group", console.UpdatePolicyConfig)
		consoleStorage.POST("/attachments/-/upload", console.UploadAttachment)
		consoleStorage.POST("/attachments/-/upload-from-url", console.ExternalTransferAttachment)
	}

	// Public API storage endpoints (no auth required)
	apiStorage := engine.Group(router.GroupVersionAPIStorage.Path())
	{
		apiStorage.GET("/thumbnails/-/via-uri", console.GetThumbnailViaURI)
	}
}
