package router

import (
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"

	"openolah/internal/extension/resource"
	"openolah/internal/search"
	"openolah/internal/stats"
	"openolah/internal/theme"
)

type Router interface {
	Register(r *gin.Engine, deps *Dependencies)
}

type Dependencies struct {
	DB              *gorm.DB
	ExtClient       resource.ExtensionClient
	StatsService    *stats.StatsService
	ThemeManager    *theme.ThemeManager
	TemplateEngine  *theme.TemplateEngine
	ResourceCache   *theme.ResourceCache
	Config          *Config
	SearchEngine    search.SearchEngine
}

type Config struct {
	ThemeDir  string
	PluginDir string
	UIDistDir string
	DevUIDir  string
	DataDir   string
	IsDevMode bool
}

func NewConfig() *Config {
	return &Config{
		ThemeDir:  "./data/themes",
		PluginDir: "./data/plugins",
		UIDistDir: "./ui/build/dist/ui",
		DevUIDir:  "./ui",
		DataDir:   "./data",
		IsDevMode: false,
	}
}

func (c *Config) GetUIDistDir() string {
	if c.IsDevMode {
		return c.DevUIDir
	}
	return c.UIDistDir
}

type GroupVersion struct {
	Group   string
	Version string
}

func (gv GroupVersion) Path() string {
	return "/apis/" + gv.Group + "/" + gv.Version
}

var (
	GroupVersionConsole = GroupVersion{
		Group:   "api.console.halo.run",
		Version: "v1alpha1",
	}

	GroupVersionConsoleAPI = GroupVersion{
		Group:   "console.api.halo.run",
		Version: "v1alpha1",
	}

	GroupVersionContent = GroupVersion{
		Group:   "content.halo.run",
		Version: "v1alpha1",
	}

	GroupVersionPublic = GroupVersion{
		Group:   "api.content.halo.run",
		Version: "v1alpha1",
	}

	GroupVersionUC = GroupVersion{
		Group:   "uc.api.halo.run",
		Version: "v1alpha1",
	}

	GroupVersionNotification = GroupVersion{
		Group:   "api.notification.halo.run",
		Version: "v1alpha1",
	}

	GroupVersionStorage = GroupVersion{
		Group:   "storage.halo.run",
		Version: "v1alpha1",
	}

	GroupVersionConsoleStorage = GroupVersion{
		Group:   "console.api.storage.halo.run",
		Version: "v1alpha1",
	}

	GroupVersionAPIStorage = GroupVersion{
		Group:   "api.storage.halo.run",
		Version: "v1alpha1",
	}

	GroupVersionAuth = GroupVersion{
		Group:   "auth.halo.run",
		Version: "v1alpha1",
	}

	GroupVersionAPI = GroupVersion{
		Group:   "api.halo.run",
		Version: "v1alpha1",
	}

	GroupVersionPlugin = GroupVersion{
		Group:   "plugin.halo.run",
		Version: "v1alpha1",
	}
)
