package plugin

import (
	"fmt"
	"os"
	"path/filepath"

	"gopkg.in/yaml.v3"
)

const (
	PluginMetaFile = "plugin.yaml"
)

var CoreVersion = "v1.0.0"

type Loader struct {
	pluginDir string
	manager   *PluginManager
}

func NewLoader(pluginDir string, manager *PluginManager) *Loader {
	return &Loader{
		pluginDir: pluginDir,
		manager:   manager,
	}
}

func (l *Loader) LoadFromFile(pluginPath string) (*Plugin, error) {
	metaPath := filepath.Join(pluginPath, PluginMetaFile)

	data, err := os.ReadFile(metaPath)
	if err != nil {
		return nil, fmt.Errorf("failed to read plugin.yaml: %w", err)
	}

	var metadata Metadata
	if err := yaml.Unmarshal(data, &metadata); err != nil {
		return nil, fmt.Errorf("failed to parse plugin.yaml: %w", err)
	}

	if err := l.validateMetadata(&metadata); err != nil {
		return nil, fmt.Errorf("invalid plugin metadata: %w", err)
	}

	plugin := &Plugin{
		Metadata:    metadata,
		State:       StateInstalled,
		InstallPath: pluginPath,
	}

	if err := plugin.CheckDependencies(CoreVersion); err != nil {
		return nil, err
	}

	return plugin, nil
}

func (l *Loader) Load(name string) (*Plugin, error) {
	pluginPath := filepath.Join(l.pluginDir, name)

	info, err := os.Stat(pluginPath)
	if err != nil {
		return nil, fmt.Errorf("plugin directory not found: %w", err)
	}

	if !info.IsDir() {
		return nil, fmt.Errorf("plugin path is not a directory")
	}

	return l.LoadFromFile(pluginPath)
}

func (l *Loader) LoadAll() ([]*Plugin, error) {
	entries, err := os.ReadDir(l.pluginDir)
	if err != nil {
		return nil, fmt.Errorf("failed to read plugin directory: %w", err)
	}

	var plugins []*Plugin

	for _, entry := range entries {
		if !entry.IsDir() {
			continue
		}

		pluginPath := filepath.Join(l.pluginDir, entry.Name())

		plugin, err := l.LoadFromFile(pluginPath)
		if err != nil {
			fmt.Printf("Failed to load plugin %s: %v\n", entry.Name(), err)
			continue
		}

		plugins = append(plugins, plugin)
	}

	return plugins, nil
}

func (l *Loader) Install(name string) (*Plugin, error) {
	existing, ok := l.manager.Get(name)
	if ok && existing.State != StateStopped && existing.State != StateInstalled {
		return nil, fmt.Errorf("plugin %s is already installed and running", name)
	}

	plugin, err := l.Load(name)
	if err != nil {
		return nil, err
	}

	l.manager.Register(plugin)

	return plugin, nil
}

func (l *Loader) Uninstall(name string) error {
	plugin, ok := l.manager.Get(name)
	if !ok {
		return fmt.Errorf("plugin %s not found", name)
	}

	if plugin.GetState() == StateRunning {
		if err := plugin.Stop(); err != nil {
			return fmt.Errorf("failed to stop plugin before uninstall: %w", err)
		}
	}

	l.manager.Unregister(name)

	return nil
}

func (l *Loader) validateMetadata(metadata *Metadata) error {
	if metadata.Name == "" {
		return fmt.Errorf("plugin name is required")
	}

	if metadata.Version == "" {
		return fmt.Errorf("plugin version is required")
	}

	if metadata.Entry == "" {
		return fmt.Errorf("plugin entry point is required")
	}

	return nil
}

func SetCoreVersion(version string) {
	CoreVersion = version
}
