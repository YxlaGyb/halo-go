package console

import (
	"gorm.io/gorm"

	"openolah/internal/extension/resource"
	"openolah/internal/handler/shared"
	"openolah/internal/service"
)

var DB *gorm.DB
var ExtClient resource.ExtensionClient

func SetDB(db *gorm.DB) {
	DB = db
}

func SetExtensionClient(client resource.ExtensionClient) {
	ExtClient = client
	shared.SetExtensionClient(client)
	initControllers()
}

func initControllers() {
	if ExtClient != nil {
		userService := service.NewUserService(ExtClient)
		defaultUserController = NewUserController(userService)
		defaultAuthController = NewAuthController(userService)
		
		pageService := service.NewPageService(ExtClient)
		snapshotService := service.NewSnapshotService(ExtClient)
		defaultPageController = NewPageController(pageService, snapshotService, userService, ExtClient)
	}
}
