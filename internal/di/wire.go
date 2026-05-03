//go:build wireinject
// +build wireinject

package di

import (
	"github.com/google/wire"
	"go.uber.org/zap"
	"gorm.io/gorm"
	"openolah/internal/controller"
	"openolah/internal/extension/resource"
	"openolah/internal/extension/scheme"
	"openolah/internal/repository"
	"openolah/internal/search"
	"openolah/internal/service"
	"openolah/pkg/config"
	"openolah/pkg/db"
	"openolah/pkg/logger"
)

var ProviderSet = wire.NewSet(
	config.NewConfig,
	logger.NewLogger,
	db.NewDB,
	NewSchemeManager,
	NewExtensionStore,
	NewExtensionClient,
	repository.NewPostRepository,
	service.NewPostService,
	controller.NewPostController,
	NewSearchEngine,
)

type App struct {
	Config         *config.Config
	DB             *gorm.DB
	Logger         *zap.Logger
	PostController *controller.PostController
	SearchEngine   search.SearchEngine
}

func NewApp(cfg *config.Config, database *gorm.DB, log *zap.Logger, postController *controller.PostController, searchEngine search.SearchEngine) *App {
	return &App{
		Config:         cfg,
		DB:             database,
		Logger:         log,
		PostController: postController,
		SearchEngine:   searchEngine,
	}
}

func NewSchemeManager() *resource.SchemeManager {
	return scheme.NewDefaultSchemeManager()
}

func NewExtensionStore(db *gorm.DB, schemeMgr *resource.SchemeManager) resource.ExtensionStore {
	return resource.NewPostgresExtensionStore(db, schemeMgr)
}

func NewExtensionClient(store resource.ExtensionStore, schemeMgr *resource.SchemeManager) resource.ExtensionClient {
	return resource.NewExtensionClient(store, schemeMgr)
}

func NewSearchEngine() search.SearchEngine {
	engine, err := search.NewTantivySearchEngine("./data")
	if err != nil {
		panic(err)
	}
	return engine
}

func InitializeApp() (*App, error) {
	wire.Build(ProviderSet, NewApp)
	return &App{}, nil
}
