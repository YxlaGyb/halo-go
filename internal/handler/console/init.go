package console

import (
	"gorm.io/gorm"

	"openolah/internal/extension/resource"
	"openolah/internal/handler/content"
	"openolah/internal/handler/shared"
	"openolah/internal/search"
	"openolah/internal/service"
)

var DB *gorm.DB
var ExtClient resource.ExtensionClient
var SearchEngine search.SearchEngine

func SetDB(db *gorm.DB) {
	DB = db
}

func SetExtensionClient(client resource.ExtensionClient) {
	ExtClient = client
	shared.SetExtensionClient(client)
	initControllers()
}

func SetSearchEngine(engine search.SearchEngine) {
	SearchEngine = engine
}

func initControllers() {
	if ExtClient != nil {
		userService := service.NewUserService(ExtClient)
		defaultUserController = NewUserController(userService)
		defaultAuthController = NewAuthController(userService)
		
		pageService := service.NewPageService(ExtClient, SearchEngine)
		snapshotService := service.NewSnapshotService(ExtClient)
		defaultPageController = NewPageController(pageService, snapshotService, userService, ExtClient)
		
		content.InitSnapshotHandler(snapshotService)
	}
}
