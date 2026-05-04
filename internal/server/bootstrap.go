package server

import (
	"context"
	"os"
	"time"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"

	"openolah/internal/extension/resource"
	"openolah/internal/extension/scheme"
	"openolah/internal/extension/settings"
	handlerConsole "openolah/internal/handler/console"
	"openolah/internal/router"
	"openolah/internal/router/api"
	"openolah/internal/router/console"
	"openolah/internal/router/content"
	"openolah/internal/router/migration"
	"openolah/internal/router/public"
	"openolah/internal/router/root"
	routerSetup "openolah/internal/router/setup"
	"openolah/internal/router/uc"
	"openolah/internal/router/ui"
	appSetup "openolah/internal/setup"
	"openolah/internal/stats"
	"openolah/internal/search"
	"openolah/internal/theme"
	themeRouter "openolah/internal/theme/router"
)

func initDirectories() error {
	dirs := []string{
		DefaultThemeDir,
		DefaultPluginDir,
		DefaultDataDir,
	}
	for _, dir := range dirs {
		if err := os.MkdirAll(dir, 0755); err != nil {
			return err
		}
	}
	return nil
}

func Bootstrap(engine *gin.Engine, db *gorm.DB, searchEngine search.SearchEngine) error {
	if err := initDirectories(); err != nil {
		return err
	}

	if err := db.AutoMigrate(&resource.ExtensionStoreRecord{}); err != nil {
		return err
	}

	deps := initServices(db, engine, searchEngine)
	registry := router.NewRegistry(engine, deps)

	registerAllRoutes(registry, db)

	tr := themeRouter.NewThemeRouter(engine, deps.ThemeManager, deps.TemplateEngine, deps.ExtClient, db)
	tr.RegisterRoutes()

	return nil
}

func initServices(db *gorm.DB, r *gin.Engine, searchEngine search.SearchEngine) *router.Dependencies {
	handlerConsole.SetDB(db)

	schemeMgr := scheme.NewDefaultSchemeManager()
	extStore := resource.NewPostgresExtensionStore(db, schemeMgr)
	extClient := resource.NewExtensionClient(extStore, schemeMgr)
	
	handlerConsole.SetSearchEngine(searchEngine)
	handlerConsole.SetExtensionClient(extClient)

	statsService := stats.NewStatsService(db, extClient)
	handlerConsole.SetStatsService(statsService)

	appSetup.InitDB(db)
	handlerConsole.InitBackupServices(db, extClient, DefaultDataDir, DefaultDataDir+"/backups")
	handlerConsole.InitPluginSystem(DefaultPluginDir, r)

	themeManager := theme.InitThemeManager(DefaultThemeDir)
	templateEngine := theme.InitTemplateEngine(themeManager)
	resourceCache := theme.InitResourceCache(DefaultThemeDir, 64<<20, 10*time.Minute)

	if themeManager != nil && themeManager.GetActiveTheme() == nil {
		activeThemeName := ""
		cm := &settings.ConfigMap{}
		ctx := context.Background()
		if err := extClient.Get(ctx, "system-active-theme", cm); err == nil && cm.Data != nil {
			if name, ok := cm.Data["value"]; ok && name != "" {
				activeThemeName = name
			}
		}

		if activeThemeName == "" {
			themes := themeManager.List()
			if len(themes) > 0 {
				activeThemeName = themes[0].Metadata.Name
			}
		}

		if activeThemeName != "" {
			if err := themeManager.SetActiveTheme(activeThemeName); err == nil {
				if resourceCache != nil {
					_ = resourceCache.PreloadTheme(activeThemeName)
				}
			}
		}
	}

	cfg := router.NewConfig()
	cfg.ThemeDir = DefaultThemeDir
	cfg.PluginDir = DefaultPluginDir
	cfg.UIDistDir = DefaultUIDistDir
	cfg.DevUIDir = DevUIDir
	cfg.DataDir = DefaultDataDir
	cfg.IsDevMode = !dirExists(DefaultUIDistDir)

	return &router.Dependencies{
		DB:             db,
		ExtClient:      extClient,
		StatsService:   statsService,
		ThemeManager:   themeManager,
		TemplateEngine: templateEngine,
		ResourceCache:  resourceCache,
		Config:         cfg,
		SearchEngine:   searchEngine,
	}
}

func registerAllRoutes(registry *router.Registry, db *gorm.DB) {
	registry.Register(
		api.NewAPIRouter(),
		api.NewAuthProviderRouter(),
		api.NewSearchRouter(),
		api.NewPluginRouter(),
		root.NewPreviewRouter(),
		root.NewActuatorRouter(),
		routerSetup.NewSetupRouter(db),
		ui.NewConsoleRouter(),
		ui.NewPublicRouter(),
	)

	registry.Register(
		console.NewAuthRouter(),
		console.NewPostRouter(),
		console.NewPageRouter(),
		console.NewTagRouter(),
		console.NewCategoryRouter(),
		console.NewUserRouter(),
		console.NewRoleRouter(),
		console.NewMenuRouter(),
		console.NewPluginRouter(),
		console.NewThemeRouter(),
		console.NewAttachmentRouter(),
		console.NewSettingRouter(),
		console.NewCommentRouter(),
		console.NewAuthProviderRouter(),
		console.NewExtensionRouter(),
		console.NewStatsRouter(),
		console.NewSystemConfigRouter(),
	)

	registry.Register(
		content.NewPostRouter(),
		content.NewPageRouter(),
		content.NewCategoryRouter(),
		content.NewTagRouter(),
		content.NewSnapshotRouter(),
	)

	registry.Register(
		public.NewPostRouter(),
	)

	registry.Register(
		uc.NewUserPreferenceRouter(),
		uc.NewNotificationRouter(),
		uc.NewStorageRouter(),
		uc.NewSettingRouter(),
		uc.NewSecurityRouter(),
		uc.NewPostRouter(),
	)

	registry.Register(
		migration.NewBackupRouter(),
	)
}

func dirExists(path string) bool {
	info, err := os.Stat(path)
	return err == nil && info.IsDir()
}
