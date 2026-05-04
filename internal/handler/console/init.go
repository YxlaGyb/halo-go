package console

import (
	"time"

	"gorm.io/gorm"

	"openolah/internal/extension/resource"
	"openolah/internal/handler/content"
	"openolah/internal/handler/shared"
	"openolah/internal/search"
	"openolah/internal/service"
)

// LegacyUserModel 用于兼容旧版数据库用户表
type LegacyUserModel struct {
	ID          uint      `gorm:"primaryKey"`
	Username    string    `gorm:"column:username"`
	Email       string    `gorm:"column:email"`
	Password    string    `gorm:"column:password"`
	Nickname    string    `gorm:"column:nickname"`
	Avatar      string    `gorm:"column:avatar"`
	Role        string    `gorm:"column:role"`
	Description string    `gorm:"column:description"`
	CreatedAt   time.Time `gorm:"column:created_at"`
	UpdatedAt   time.Time `gorm:"column:updated_at"`
}

func (LegacyUserModel) TableName() string {
	return "users"
}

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
