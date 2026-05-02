package server

import (
	"context"
	"fmt"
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
	"openolah/internal/setup"
	"openolah/internal/stats"
	"openolah/internal/theme"
	themeRouter "openolah/internal/theme/router"
)

func Bootstrap(r *gin.Engine, db *gorm.DB) error {
	if err := initDirectories(); err != nil {
		return err
	}

	if err := db.AutoMigrate(&resource.ExtensionStoreRecord{}); err != nil {
		return fmt.Errorf("auto migrate extension store: %w", err)
	}

	deps := initServices(db, r)
	registry := router.NewRegistry(r, deps)

	registerAllRoutes(registry, db)

	tr := themeRouter.NewThemeRouter(r, deps.ThemeManager, deps.TemplateEngine, deps.ExtClient, db)
	tr.RegisterRoutes()

	return nil
}

func initDirectories() error {
	dirs := []string{
		DefaultThemeDir,
		DefaultPluginDir,
		DefaultDataDir,
	}
	for _, dir := range dirs {
		if err := os.MkdirAll(dir, 0755); err != nil {
			return fmt.Errorf("create directory %s: %w", dir, err)
		}
	}
	return nil
}

func initServices(db *gorm.DB, r *gin.Engine) *router.Dependencies {
	handlerConsole.SetDB(db)

	schemeMgr := scheme.NewDefaultSchemeManager()
	extStore := resource.NewPostgresExtensionStore(db, schemeMgr)
	extClient := resource.NewExtensionClient(extStore, schemeMgr)
	handlerConsole.SetExtensionClient(extClient)
	handlerConsole.SetBackupClient(extClient)

	handlerConsole.SetStatsService(stats.NewStatsService(db, extClient))

	setup.InitDB(db)
	handlerConsole.InitBackupServices()
	handlerConsole.InitPluginSystem(DefaultPluginDir, r)

	themeManager := theme.InitThemeManager(DefaultThemeDir)
	templateEngine := theme.InitTemplateEngine(themeManager)
	resourceCache := theme.InitResourceCache(DefaultThemeDir, 64<<20, 10*time.Minute)

	if themeManager != nil && themeManager.GetActiveTheme() == nil {
		// Try to load active theme from ConfigMap
		activeThemeName := ""
		cm := &settings.ConfigMap{}
		ctx := context.Background()
		if err := extClient.Get(ctx, "system-active-theme", cm); err == nil && cm.Data != nil {
			if name, ok := cm.Data["value"]; ok && name != "" {
				activeThemeName = name
			}
		}

		// If no saved theme or saved theme not found, use the first available theme
		if activeThemeName == "" {
			themes := themeManager.List()
			if len(themes) > 0 {
				activeThemeName = themes[0].Metadata.Name
			}
		}

		// Activate the theme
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
		StatsService:   stats.NewStatsService(db, extClient),
		ThemeManager:   themeManager,
		TemplateEngine: templateEngine,
		ResourceCache:  resourceCache,
		Config:         cfg,
	}
}

func registerAllRoutes(registry *router.Registry, db *gorm.DB) {
	registry.Register(
		api.NewAPIRouter(),
		api.NewAuthProviderRouter(),
		api.NewSearchRouter(),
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
		console.NewBackupRouter(),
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
	)

	registry.Register(
		migration.NewBackupRouter(),
	)
}

func dirExists(path string) bool {
	info, err := os.Stat(path)
	return err == nil && info.IsDir()
}
