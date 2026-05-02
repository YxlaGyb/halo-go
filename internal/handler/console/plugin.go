package console

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"openolah/internal/plugin"
	"openolah/internal/plugin/manager"
)

var (
	pluginManager   *plugin.PluginManager
	pluginLoader    *plugin.Loader
	pluginConfigMgr *plugin.ConfigManager
	processManager  *manager.PluginProcessManager
	dynamicRouter   *manager.DynamicRouter
)

func InitPluginSystem(pluginDir string, ginEngine *gin.Engine) {
	pluginManager = plugin.NewPluginManager()
	pluginLoader = plugin.NewLoader(pluginDir, pluginManager)
	pluginConfigMgr = plugin.NewConfigManager(pluginDir + "/config")
	processManager = manager.NewPluginProcessManager()
	dynamicRouter = manager.NewDynamicRouter(ginEngine)

	pluginManager.SetProcessManager(processManager)
}

type PluginInfoResponse struct {
	Name         string                   `json:"name"`
	Version      string                   `json:"version"`
	Description  string                   `json:"description"`
	Author       string                   `json:"author"`
	State        string                   `json:"state"`
	APIs         []plugin.API             `json:"apis"`
	Settings     []plugin.MetadataSetting `json:"settings"`
	InstallPath  string                   `json:"install_path"`
	StartTime    string                   `json:"start_time,omitempty"`
	RestartCount int                      `json:"restart_count"`
}

func ListPlugins(c *gin.Context) {
	if pluginManager == nil {
		c.JSON(http.StatusOK, gin.H{"items": []interface{}{}})
		return
	}

	plugins := pluginManager.List()

	items := make([]PluginInfoResponse, 0, len(plugins))
	for _, p := range plugins {
		items = append(items, PluginInfoResponse{
			Name:         p.Metadata.Name,
			Version:      p.Metadata.Version,
			Description:  p.Metadata.Description,
			Author:       p.Metadata.Author,
			State:        string(p.GetState()),
			APIs:         p.Metadata.APIs,
			Settings:     p.Metadata.Settings,
			InstallPath:  p.InstallPath,
			RestartCount: p.RestartCnt,
		})
	}

	c.JSON(http.StatusOK, gin.H{
		"items": items,
	})
}

func GetPlugin(c *gin.Context) {
	name := c.Param("name")

	if pluginManager == nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Plugin not found"})
		return
	}

	p, ok := pluginManager.Get(name)
	if !ok {
		c.JSON(http.StatusNotFound, gin.H{"error": "Plugin not found"})
		return
	}

	c.JSON(http.StatusOK, PluginInfoResponse{
		Name:         p.Metadata.Name,
		Version:      p.Metadata.Version,
		Description:  p.Metadata.Description,
		Author:       p.Metadata.Author,
		State:        string(p.GetState()),
		APIs:         p.Metadata.APIs,
		Settings:     p.Metadata.Settings,
		InstallPath:  p.InstallPath,
		StartTime:    p.StartTime.Format("2006-01-02 15:04:05"),
		RestartCount: p.RestartCnt,
	})
}

func InstallPlugin(c *gin.Context) {
	var req struct {
		Name string `json:"name" binding:"required"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if pluginLoader == nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "plugin system not initialized"})
		return
	}

	p, err := pluginLoader.Install(req.Name)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	if len(p.Metadata.Settings) > 0 && pluginConfigMgr != nil {
		pluginConfigMgr.MergeDefaults(p.Metadata.Name, p.Metadata.Settings)
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "Plugin installed successfully",
		"name":    p.Metadata.Name,
	})
}

func UninstallPlugin(c *gin.Context) {
	name := c.Param("name")

	if pluginLoader == nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "plugin system not initialized"})
		return
	}

	if err := pluginLoader.Uninstall(name); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	if dynamicRouter != nil {
		dynamicRouter.UnregisterPluginRoutes(name)
	}

	c.JSON(http.StatusOK, gin.H{"message": "Plugin uninstalled successfully"})
}

func StartPlugin(c *gin.Context) {
	name := c.Param("name")

	if pluginManager == nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Plugin not found"})
		return
	}

	p, ok := pluginManager.Get(name)
	if !ok {
		c.JSON(http.StatusNotFound, gin.H{"error": "Plugin not found"})
		return
	}

	if err := p.Start(); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	if dynamicRouter != nil {
		for _, api := range p.Metadata.APIs {
			routes := []manager.Route{
				{
					Path:    api.Path,
					Methods: api.Methods,
					Handler: func(c *gin.Context) {
						c.JSON(http.StatusOK, gin.H{
							"message": "Plugin handler",
							"plugin":  name,
						})
					},
				},
			}
			dynamicRouter.RegisterPluginRoutes(name, routes)
		}
	}

	c.JSON(http.StatusOK, gin.H{"message": "Plugin started successfully"})
}

func StopPlugin(c *gin.Context) {
	name := c.Param("name")

	if pluginManager == nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Plugin not found"})
		return
	}

	p, ok := pluginManager.Get(name)
	if !ok {
		c.JSON(http.StatusNotFound, gin.H{"error": "Plugin not found"})
		return
	}

	if err := p.Stop(); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	if dynamicRouter != nil {
		dynamicRouter.UnregisterPluginRoutes(name)
	}

	c.JSON(http.StatusOK, gin.H{"message": "Plugin stopped successfully"})
}

func RestartPlugin(c *gin.Context) {
	name := c.Param("name")

	if pluginManager == nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Plugin not found"})
		return
	}

	p, ok := pluginManager.Get(name)
	if !ok {
		c.JSON(http.StatusNotFound, gin.H{"error": "Plugin not found"})
		return
	}

	if err := p.Restart(); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Plugin restarted successfully"})
}

func GetPluginConfig(c *gin.Context) {
	name := c.Param("name")

	if pluginManager == nil || pluginConfigMgr == nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Plugin not found"})
		return
	}

	_, ok := pluginManager.Get(name)
	if !ok {
		c.JSON(http.StatusNotFound, gin.H{"error": "Plugin not found"})
		return
	}

	settings, err := pluginConfigMgr.GetSettings(name)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, settings)
}

func SetPluginConfig(c *gin.Context) {
	name := c.Param("name")

	if pluginManager == nil || pluginConfigMgr == nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Plugin not found"})
		return
	}

	_, ok := pluginManager.Get(name)
	if !ok {
		c.JSON(http.StatusNotFound, gin.H{"error": "Plugin not found"})
		return
	}

	var req struct {
		Data map[string]string `json:"data" binding:"required"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if err := pluginConfigMgr.Save(name, req.Data); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Plugin config saved successfully"})
}

func GetPluginRoutes(c *gin.Context) {
	name := c.Param("name")

	if dynamicRouter == nil {
		c.JSON(http.StatusOK, gin.H{"routes": []interface{}{}})
		return
	}

	routes := dynamicRouter.GetPluginRoutes(name)

	routeList := make([]map[string]interface{}, 0)
	for _, r := range routes {
		routeList = append(routeList, map[string]interface{}{
			"path":    r.Path,
			"methods": r.Methods,
		})
	}

	c.JSON(http.StatusOK, gin.H{"routes": routeList})
}

func ShutdownPlugins(c *gin.Context) {
	if pluginManager != nil {
		pluginManager.StopAll()
	}
	if processManager != nil {
		processManager.Shutdown()
	}
	c.JSON(http.StatusOK, gin.H{"message": "All plugins stopped"})
}

func GetPluginBundleJS(c *gin.Context) {
	c.Header("Content-Type", "application/javascript")
	c.Header("Cache-Control", "public, max-age=31536000")
	c.String(http.StatusOK, "// No plugins loaded\n")
}

func GetPluginBundleCSS(c *gin.Context) {
	c.Header("Content-Type", "text/css")
	c.Header("Cache-Control", "public, max-age=31536000")
	c.String(http.StatusOK, "/* No plugins loaded */\n")
}
