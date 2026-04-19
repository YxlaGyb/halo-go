package server

import (
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"time"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"

	"openolah/internal/extension/resource"
	"openolah/internal/extension/scheme"
	"openolah/internal/handlers"
	"openolah/internal/middleware"
	"openolah/internal/models"
	"openolah/internal/setup"
	"openolah/internal/stats"
	"openolah/internal/theme"
)

const (
	defaultThemeDir  = "./data/themes"
	defaultPluginDir = "./data/plugins"
	defaultUIDistDir = "./ui/build/dist/ui"
	devUIDir         = "./ui"
)

func Bootstrap(r *gin.Engine, db *gorm.DB) error {
	if err := os.MkdirAll(defaultThemeDir, 0755); err != nil {
		return fmt.Errorf("create theme dir: %w", err)
	}
	if err := os.MkdirAll(defaultPluginDir, 0755); err != nil {
		return fmt.Errorf("create plugin dir: %w", err)
	}
	if err := os.MkdirAll("./data", 0755); err != nil {
		return fmt.Errorf("create data dir: %w", err)
	}

	if err := models.AutoMigrate(db); err != nil {
		return fmt.Errorf("auto migrate models: %w", err)
	}

	if err := db.AutoMigrate(&resource.ExtensionStoreRecord{}); err != nil {
		return fmt.Errorf("auto migrate extension store: %w", err)
	}

	handlers.SetDB(db)
	handlers.SetBackupDB(db)
	handlers.SetStatsService(stats.NewStatsService(db))

	schemeMgr := scheme.NewDefaultSchemeManager()
	extStore := resource.NewPostgresExtensionStore(db, schemeMgr)
	extClient := resource.NewExtensionClient(extStore, schemeMgr)
	handlers.SetExtensionClient(extClient)

	setup.InitDB(db)
	handlers.InitBackupServices()
	handlers.InitPluginSystem(defaultPluginDir, r)

	themeManager := theme.InitThemeManager(defaultThemeDir)
	templateEngine := theme.InitTemplateEngine(themeManager)
	resourceCache := theme.InitResourceCache(defaultThemeDir, 64<<20, 10*time.Minute)

	if themeManager != nil && themeManager.GetActiveTheme() == nil {
		themes := themeManager.List()
		if len(themes) > 0 {
			_ = themeManager.SetActiveTheme(themes[0].Metadata.Name)
			if resourceCache != nil {
				_ = resourceCache.PreloadTheme(themes[0].Metadata.Name)
			}
		}
	}

	r.Use(middleware.SetupRedirectMiddleware())

	registerSetupRoutes(r, db)
	registerConsoleAndUCRoutes(r)
	registerPublicSiteRoutes(r, db, themeManager, templateEngine, resourceCache)
	registerConsoleAPIRoutes(r)
	registerContentAPIRoutes(r)
	registerPublicAPIRoutes(r)
	registerUCAPIRoutes(r, db)
	return nil
}

func registerSetupRoutes(r *gin.Engine, db *gorm.DB) {
	setupHTML := filepath.Join("./internal/templates", "setup.html")

	r.GET("/system/setup", func(c *gin.Context) {
		if setup.IsInitialized() {
			c.Redirect(http.StatusFound, "/console/")
			return
		}
		if fileExists(setupHTML) {
			c.File(setupHTML)
			return
		}
		c.String(http.StatusNotFound, "Setup page not found")
	})

	r.POST("/system/setup", handlers.SetupHandler(db))
	r.POST("/system/setup/database/test", handlers.TestDatabaseConnection)
	r.POST("/system/setup/multi-step", handlers.MultiStepSetupHandler())

	r.GET("/apis/api.console.halo.run/v1alpha1/system/is-setup", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{
			"isInitialized": setup.IsInitialized(),
		})
	})

	api := r.Group("/api/v1")
	{
		api.GET("/system/setup", func(c *gin.Context) {
			c.JSON(http.StatusOK, gin.H{
				"isInitialized": setup.IsInitialized(),
			})
		})

		api.POST("/system/setup", handlers.ExtendedSetupHandler())

		api.POST("/system/setup/database/test", handlers.TestDatabaseConnection)
	}
}

func registerConsoleAndUCRoutes(r *gin.Engine) {
	uiDistDir := defaultUIDistDir
	uiAssetsDir := filepath.Join(uiDistDir, "ui-assets")

	isDevMode := !dirExists(uiDistDir)
	if isDevMode {
		uiDistDir = devUIDir
		uiAssetsDir = filepath.Join(devUIDir, "ui-assets")
	}

	if dirExists(uiAssetsDir) {
		r.Static("/ui-assets", uiAssetsDir)
	}

	templateStaticDir := "./internal/templates/static"
	if dirExists(filepath.Join(templateStaticDir, "styles")) {
		r.Static("/styles", filepath.Join(templateStaticDir, "styles"))
	}
	if dirExists(filepath.Join(templateStaticDir, "js")) {
		r.Static("/js", filepath.Join(templateStaticDir, "js"))
	}
	if dirExists(filepath.Join(templateStaticDir, "images")) {
		r.Static("/images", filepath.Join(templateStaticDir, "images"))
	}

	consoleHTML := filepath.Join(uiDistDir, "console.html")
	ucHTML := filepath.Join(uiDistDir, "uc.html")

	r.GET("/login", func(c *gin.Context) {
		loginHTML := filepath.Join("./internal/templates", "login.html")
		if fileExists(loginHTML) {
			c.File(loginHTML)
			return
		}
		serveUIEntry(c, consoleHTML, isDevMode, "console")
	})
	r.HEAD("/login", func(c *gin.Context) {
		loginHTML := filepath.Join("./internal/templates", "login.html")
		if fileExists(loginHTML) {
			c.File(loginHTML)
			return
		}
		serveUIEntry(c, consoleHTML, isDevMode, "console")
	})

	r.GET("/console", func(c *gin.Context) {
		serveUIEntry(c, consoleHTML, isDevMode, "console")
	})
	r.GET("/console/*action", func(c *gin.Context) {
		serveUIEntry(c, consoleHTML, isDevMode, "console")
	})

	r.GET("/uc", func(c *gin.Context) {
		serveUIEntry(c, ucHTML, isDevMode, "uc")
	})
	r.GET("/uc/*action", func(c *gin.Context) {
		serveUIEntry(c, ucHTML, isDevMode, "uc")
	})

	if isDevMode {
		r.Static("/console-src", filepath.Join(devUIDir, "console-src"))
		r.Static("/uc-src", filepath.Join(devUIDir, "uc-src"))
		r.Static("/packages", filepath.Join(devUIDir, "packages"))
	}
}

func registerPublicSiteRoutes(r *gin.Engine, db *gorm.DB, themeManager *theme.ThemeManager, templateEngine *theme.TemplateEngine, resourceCache *theme.ResourceCache) {
	if themeManager != nil && resourceCache != nil {
		resourceHandler := theme.NewResourceHandler(themeManager, resourceCache)
		r.GET("/assets/*path", gin.WrapH(resourceHandler))
		r.GET("/static/*path", gin.WrapH(resourceHandler))
	}

	r.Static("/uploads", "./data/uploads")

	r.GET("/actuator/globalinfo", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{
			"externalUrl":                   "",
			"timeZone":                      "Asia/Shanghai",
			"locale":                        "zh",
			"allowComments":                 true,
			"allowAnonymousComments":        true,
			"allowRegistration":             true,
			"postSlugGenerationStrategy":    "generateByTitle",
			"mustVerifyEmailOnRegistration": false,
			"siteTitle":                     "OpenOlah",
		})
	})
	
	r.GET("/actuator/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{
			"status": "UP",
		})
	})

	r.GET("/", func(c *gin.Context) {
		if renderThemeHome(c, db, themeManager, templateEngine) {
			return
		}

		consoleHTML := filepath.Join(defaultUIDistDir, "console.html")
		if !fileExists(consoleHTML) {
			consoleHTML = filepath.Join(devUIDir, "console.html")
		}

		if fileExists(consoleHTML) {
			c.Redirect(http.StatusFound, "/console/")
			return
		}

		c.Data(http.StatusOK, "text/html; charset=utf-8", []byte(`<html>
<head><title>OpenOlah</title></head>
<body style="font-family: system-ui, sans-serif; padding: 40px; text-align: center;">
<h1>🎉 OpenOlah Server</h1>
<p>Welcome to OpenOlah!</p>
<p><a href="/console/">Go to Console</a> | <a href="/uc/">Go to User Center</a></p>
<hr style="margin: 20px 0; border: none; border-top: 1px solid #eee;">
<p style="color: #888; font-size: 14px;">
No active theme found. Please install and activate a theme, or build the UI.<br>
Run <code>pnpm dev</code> in <code>ui/</code> for development.
</p>
</body>
</html>`))
	})
}

func registerConsoleAPIRoutes(r *gin.Engine) {
	console := r.Group("/apis/api.console.halo.run/v1alpha1")
	{
		console.POST("/register", handlers.Register)
		console.POST("/login", handlers.Login)
		console.GET("/themes", handlers.ListThemes)
		console.GET("/themes/active", handlers.GetActiveTheme)
		console.GET("/themes/-/activation", handlers.GetActiveTheme)
		console.GET("/themes/:name", handlers.GetTheme)
		console.POST("/themes/:name/install", handlers.InstallTheme)
		console.DELETE("/themes/:name", handlers.UninstallTheme)
		console.PUT("/themes/:name/activate", handlers.ActivateTheme)
		console.GET("/themes/:name/templates", handlers.ListThemeTemplates)
		console.GET("/themes/:name/settings", handlers.GetThemeSettings)
		console.PUT("/themes/:name/settings", handlers.UpdateThemeSettings)
		console.GET("/plugins/-/bundle.js", handlers.GetPluginBundleJS)
		console.GET("/plugins/-/bundle.css", handlers.GetPluginBundleCSS)
	}

	protected := r.Group("/apis/api.console.halo.run/v1alpha1")
	protected.Use(middleware.AuthMiddleware())
	{
		protected.GET("/stats", handlers.GetStats)

		protected.GET("/attachments", handlers.ListAttachments)
		protected.POST("/attachments/upload", handlers.UploadAttachment)
		protected.POST("/attachments/-/upload-from-url", handlers.ExternalTransferAttachment)
		protected.GET("/attachments/:id", handlers.GetAttachment)
		protected.PUT("/attachments/:id", handlers.UpdateAttachment)
		protected.DELETE("/attachments/:id", handlers.DeleteAttachment)

		protected.GET("/posts", handlers.ListPosts)
	protected.POST("/posts", handlers.CreatePost)
	protected.GET("/posts/:id", handlers.GetPost)
	protected.PUT("/posts/:id", handlers.UpdatePost)
	protected.PATCH("/posts/:id", handlers.PatchPost)
	protected.DELETE("/posts/:id", handlers.DeletePost)
	protected.PUT("/posts/:id/recycle", handlers.RecyclePost)
	protected.PUT("/posts/:id/publish", handlers.PublishPost)
	protected.PUT("/posts/:id/unpublish", handlers.UnpublishPost)

		protected.GET("/singlepages", handlers.ListPages)
		protected.POST("/singlepages", handlers.CreatePage)
		protected.GET("/singlepages/:name", handlers.GetPage)
		protected.PUT("/singlepages/:name", handlers.UpdatePage)
		protected.PATCH("/singlepages/:name", handlers.PatchPage)
		protected.DELETE("/singlepages/:name", handlers.DeletePage)
		protected.PUT("/singlepages/:name/publish", handlers.PublishPage)
		protected.GET("/singlepages/:name/head-content", handlers.GetPageHeadContent)
		protected.GET("/singlepages/:name/release-content", handlers.GetPageReleaseContent)
		protected.PUT("/singlepages/:name/content", handlers.UpdatePageContent)
		protected.GET("/singlepages/:name/snapshot", handlers.ListPageSnapshots)
		protected.PUT("/singlepages/:name/revert-content", handlers.RevertPageContent)

		protected.GET("/categories", handlers.ListCategories)
		protected.POST("/categories", handlers.CreateCategory)
		protected.GET("/categories/:id", handlers.GetCategory)
		protected.PUT("/categories/:id", handlers.UpdateCategory)
		protected.DELETE("/categories/:id", handlers.DeleteCategory)

		protected.GET("/tags", handlers.ListTags)
		protected.POST("/tags", handlers.CreateTag)
		protected.GET("/tags/:id", handlers.GetTag)
		protected.PUT("/tags/:id", handlers.UpdateTag)
		protected.DELETE("/tags/:id", handlers.DeleteTag)

		protected.GET("/menus", handlers.ListMenus)
		protected.POST("/menus", handlers.CreateMenu)
		protected.GET("/menus/:id", handlers.GetMenu)
		protected.PUT("/menus/:id", handlers.UpdateMenu)
		protected.DELETE("/menus/:id", handlers.DeleteMenu)
		protected.GET("/menus/:id/items", handlers.ListMenuItems)
		protected.POST("/menus/:id/items", handlers.CreateMenuItem)
		protected.PUT("/menus/:id/items/:itemId", handlers.UpdateMenuItem)
		protected.DELETE("/menus/:id/items/:itemId", handlers.DeleteMenuItem)

		protected.GET("/users", handlers.ListUsers)
		protected.POST("/users", handlers.CreateUser)
		protected.GET("/users/-", handlers.GetCurrentUser)
		protected.GET("/users/-/permissions", handlers.GetUserPermissions)
		protected.GET("/users/:id", handlers.GetUser)
		protected.PUT("/users/:id", handlers.UpdateUser)
		protected.DELETE("/users/:id", handlers.DeleteUser)
		protected.PUT("/users/:id/password", handlers.UpdatePassword)

		protected.GET("/roles", handlers.ListRoles)
		protected.POST("/roles", handlers.CreateRole)
		protected.GET("/roles/:id", handlers.GetRole)
		protected.PUT("/roles/:id", handlers.UpdateRole)
		protected.DELETE("/roles/:id", handlers.DeleteRole)

		protected.GET("/settings", handlers.ListSettings)
		protected.GET("/settings/:key", handlers.GetSetting)
		protected.POST("/settings", handlers.SaveSetting)
		protected.POST("/settings/batch", handlers.SaveSettingsBatch)
		protected.DELETE("/settings/:key", handlers.DeleteSetting)
		protected.GET("/settings/seo", handlers.GetSEOSettings)
		protected.POST("/settings/seo", handlers.SaveSEOSettings)

		protected.GET("/stats/dashboard", handlers.GetDashboardStats)
		protected.GET("/stats/posts", handlers.GetPostStats)
		protected.GET("/stats/comments", handlers.GetCommentStats)
		protected.GET("/stats/users", handlers.GetUserStats)
		protected.GET("/stats/visits", handlers.GetVisitStats)
		protected.GET("/stats/recent-posts", handlers.GetRecentPosts)
		protected.GET("/stats/pending-comments", handlers.GetPendingComments)

		protected.GET("/backups", handlers.ListBackups)
		protected.POST("/backups", handlers.CreateBackup)
		protected.GET("/backups/:filename", handlers.DownloadBackup)
		protected.POST("/backups/restore", handlers.RestoreBackup)
		protected.DELETE("/backups/:filename", handlers.DeleteBackup)

		protected.GET("/plugins", handlers.ListPlugins)
		protected.GET("/plugins/:name", handlers.GetPlugin)
		protected.POST("/plugins/install", handlers.InstallPlugin)
		protected.DELETE("/plugins/:name", handlers.UninstallPlugin)
		protected.POST("/plugins/:name/start", handlers.StartPlugin)
		protected.POST("/plugins/:name/stop", handlers.StopPlugin)
		protected.POST("/plugins/:name/restart", handlers.RestartPlugin)
		protected.GET("/plugins/:name/config", handlers.GetPluginConfig)
		protected.PUT("/plugins/:name/config", handlers.SetPluginConfig)
		protected.GET("/plugins/:name/routes", handlers.GetPluginRoutes)
		protected.POST("/plugins/shutdown", handlers.ShutdownPlugins)

		protected.GET("/rolebindings", handlers.ListRoleBindings)
		protected.GET("/rolebindings/:name", handlers.GetRoleBinding)
		protected.POST("/rolebindings", handlers.CreateRoleBinding)
		protected.PUT("/rolebindings/:name", handlers.UpdateRoleBinding)
		protected.DELETE("/rolebindings/:name", handlers.DeleteRoleBinding)

		protected.GET("/configmaps", handlers.ListConfigMaps)
		protected.GET("/configmaps/:name", handlers.GetConfigMap)
		protected.POST("/configmaps", handlers.CreateConfigMap)
		protected.PUT("/configmaps/:name", handlers.UpdateConfigMap)
		protected.DELETE("/configmaps/:name", handlers.DeleteConfigMap)

		protected.GET("/secrets", handlers.ListSecrets)
		protected.GET("/secrets/:name", handlers.GetSecret)
		protected.POST("/secrets", handlers.CreateSecret)
		protected.PUT("/secrets/:name", handlers.UpdateSecret)
		protected.DELETE("/secrets/:name", handlers.DeleteSecret)

		protected.GET("/annotationsettings", handlers.ListAnnotationSettings)
		protected.GET("/annotationsettings/:name", handlers.GetAnnotationSetting)
		protected.POST("/annotationsettings", handlers.CreateAnnotationSetting)
		protected.PUT("/annotationsettings/:name", handlers.UpdateAnnotationSetting)
		protected.DELETE("/annotationsettings/:name", handlers.DeleteAnnotationSetting)

		protected.GET("/counters", handlers.ListCounters)
		protected.GET("/counters/:name", handlers.GetCounter)
		protected.POST("/counters", handlers.CreateCounter)
		protected.PUT("/counters/:name", handlers.UpdateCounter)
		protected.DELETE("/counters/:name", handlers.DeleteCounter)

		protected.GET("/auth-providers", handlers.ListAuthProviders)
		protected.GET("/auth-providers/:name", handlers.GetAuthProvider)
		protected.POST("/auth-providers", handlers.CreateAuthProvider)
		protected.PUT("/auth-providers/:name", handlers.UpdateAuthProvider)
		protected.DELETE("/auth-providers/:name", handlers.DeleteAuthProvider)
		protected.PUT("/auth-providers/:name/enable", handlers.EnableAuthProvider)
		protected.PUT("/auth-providers/:name/disable", handlers.DisableAuthProvider)

		protected.GET("/comments", handlers.ListComments)
		protected.GET("/comments/:id", handlers.GetComment)
		protected.POST("/comments", handlers.CreateComment)
		protected.PUT("/comments/:id", handlers.UpdateComment)
		protected.DELETE("/comments/:id", handlers.DeleteComment)
		protected.POST("/comments/:id/reply", handlers.CreateReply)
	}
}

func registerContentAPIRoutes(r *gin.Engine) {
	content := r.Group("/apis/content.halo.run/v1alpha1")
	{
		content.GET("/posts", handlers.ListPosts)
		content.POST("/posts", handlers.CreatePost)
		content.GET("/posts/:name", handlers.GetPost)
		content.PUT("/posts/:name", handlers.UpdatePost)
		content.PATCH("/posts/:name", handlers.PatchPost)
		content.DELETE("/posts/:name", handlers.DeletePost)
		content.PUT("/posts/:name/publish", handlers.PublishPost)
		content.PUT("/posts/:name/unpublish", handlers.UnpublishPost)
		content.GET("/posts/:name/head-content", handlers.GetPostHeadContent)

		content.GET("/singlepages", handlers.ListPages)
		content.POST("/singlepages", handlers.CreatePage)
		content.GET("/singlepages/:name", handlers.GetPage)
		content.PUT("/singlepages/:name", handlers.UpdatePage)
		content.PATCH("/singlepages/:name", handlers.PatchPage)
		content.DELETE("/singlepages/:name", handlers.DeletePage)

		content.GET("/categories", handlers.ListCategories)
		content.GET("/categories/:name", handlers.GetCategory)
		content.GET("/tags", handlers.ListTags)
		content.GET("/tags/:name", handlers.GetTag)
		
		content.GET("/snapshots/:id", handlers.GetSnapshot)
	}
}

func registerPublicAPIRoutes(r *gin.Engine) {
	public := r.Group("/apis/api.content.halo.run/v1alpha1")
	{
		public.GET("/posts", handlers.ListPublicPosts)
		public.GET("/posts/:id", handlers.GetPublicPost)
		public.GET("/categories", handlers.ListPublicCategories)
		public.GET("/tags", handlers.ListPublicTags)
		public.GET("/categories/:id/posts", handlers.ListPublicPostsByCategory)
		public.GET("/tags/:id/posts", handlers.ListPublicPostsByTag)
	}
}

func registerUCAPIRoutes(r *gin.Engine, db *gorm.DB) {
	uc := r.Group("/apis/uc.api.halo.run/v1alpha1")
	uc.Use(middleware.AuthMiddleware())
	{
		uc.GET("/user-preferences/:group", handlers.GetUserPreference(db))
		uc.PUT("/user-preferences/:group", handlers.UpdateUserPreference(db))
		uc.GET("/annotationsettings", handlers.ListAnnotationSettings)
	}

	notification := r.Group("/apis/api.notification.halo.run/v1alpha1")
	notification.Use(middleware.AuthMiddleware())
	{
		notification.GET("/userspaces/:username/notifications", handlers.ListUserNotifications)
		notification.PUT("/userspaces/:username/notifications/:name", handlers.MarkNotificationAsRead)
	}

	storage := r.Group("/apis/storage.halo.run/v1alpha1")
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

	consoleStorage := r.Group("/apis/console.api.storage.halo.run/v1alpha1")
	consoleStorage.Use(middleware.AuthMiddleware())
	{
		consoleStorage.GET("/policies/:name/configs/:group", handlers.GetPolicyConfig)
		consoleStorage.PUT("/policies/:name/configs/:group", handlers.UpdatePolicyConfig)
		consoleStorage.POST("/attachments/-/upload", handlers.UploadAttachment)
		consoleStorage.POST("/attachments/-/upload-from-url", handlers.ExternalTransferAttachment)
	}

	apiV1 := r.Group("/api/v1alpha1")
	apiV1.Use(middleware.AuthMiddleware())
	{
		apiV1.GET("/settings/:name", handlers.GetSetting)
	}
}

func renderThemeHome(c *gin.Context, db *gorm.DB, themeManager *theme.ThemeManager, templateEngine *theme.TemplateEngine) bool {
	if themeManager == nil || templateEngine == nil {
		return false
	}

	activeTheme := themeManager.GetActiveTheme()
	if activeTheme == nil {
		return false
	}

	siteTitle := "OpenOlah"
	siteDescription := "A modern blog powered by OpenOlah"

	var setting models.Setting
	if err := db.Where("`key` = ?", "site_title").First(&setting).Error; err == nil && setting.Value != "" {
		siteTitle = setting.Value
	}
	if err := db.Where("`key` = ?", "site_description").First(&setting).Error; err == nil && setting.Value != "" {
		siteDescription = setting.Value
	}

	content, err := templateEngine.Render(activeTheme.GetName(), "index.html", gin.H{
		"SiteTitle": siteTitle,
		"Site": gin.H{
			"Title":       siteTitle,
			"Description": siteDescription,
		},
		"Theme": activeTheme.Metadata,
		"Posts": []interface{}{},
	})
	if err != nil {
		fmt.Printf("Template render error: %v\n", err)
		return false
	}

	c.Data(http.StatusOK, "text/html; charset=utf-8", []byte(content))
	return true
}

func serveUIEntry(c *gin.Context, entryFile string, isDevMode bool, entryType string) {
	if fileExists(entryFile) {
		c.File(entryFile)
		return
	}

	devHint := ""
	if isDevMode {
		devHint = `<p style="color: #666;">Development mode: Run <code>pnpm dev</code> in <code>ui/</code> directory to start Vite dev server, or run <code>pnpm build</code> to build the UI.</p>`
	}

	html := fmt.Sprintf(`<html>
<head><title>%s</title></head>
<body style="font-family: system-ui, sans-serif; padding: 40px; text-align: center;">
<h1>🚧 UI Not Available</h1>
<p>The %s UI is not built yet.</p>
%s
</body>
</html>`, entryType, entryType, devHint)

	c.Data(http.StatusServiceUnavailable, "text/html; charset=utf-8", []byte(html))
}

func fileExists(path string) bool {
	info, err := os.Stat(path)
	return err == nil && !info.IsDir()
}

func dirExists(path string) bool {
	info, err := os.Stat(path)
	return err == nil && info.IsDir()
}
