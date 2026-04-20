package server

const (
	DefaultThemeDir  = "./data/themes"
	DefaultPluginDir = "./data/plugins"
	DefaultUIDistDir = "./ui/build/dist/ui"
	DevUIDir         = "./ui"
	DefaultDataDir   = "./data"
)

type ServerConfig struct {
	ThemeDir  string
	PluginDir string
	UIDistDir string
	DevUIDir  string
	DataDir   string
	IsDevMode bool
}

func NewDefaultConfig() *ServerConfig {
	return &ServerConfig{
		ThemeDir:  DefaultThemeDir,
		PluginDir: DefaultPluginDir,
		UIDistDir: DefaultUIDistDir,
		DevUIDir:  DevUIDir,
		DataDir:   DefaultDataDir,
		IsDevMode: false,
	}
}

func (c *ServerConfig) GetUIDistDir() string {
	if c.IsDevMode {
		return c.DevUIDir
	}
	return c.UIDistDir
}

func (c *ServerConfig) GetUIAssetsDir() string {
	if c.IsDevMode {
		return c.DevUIDir + "/ui-assets"
	}
	return c.UIDistDir + "/ui-assets"
}
