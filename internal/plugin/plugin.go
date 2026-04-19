package plugin

import (
	"fmt"
	"sync"
	"time"
)

type State string

const (
	StateInstalled State = "Installed"
	StateStarting  State = "Starting"
	StateRunning   State = "Running"
	StateStopping  State = "Stopping"
	StateStopped   State = "Stopped"
	StateFailed    State = "Failed"
)

type Dependency struct {
	Name    string `yaml:"name"`
	Version string `yaml:"version"`
}

type API struct {
	Path    string   `yaml:"path"`
	Methods []string `yaml:"methods"`
}

type Metadata struct {
	Name         string            `yaml:"name"`
	Version      string            `yaml:"version"`
	Description  string            `yaml:"description"`
	Author       string            `yaml:"author"`
	Entry        string            `yaml:"entry"`
	Dependencies []Dependency      `yaml:"dependencies"`
	APIs         []API             `yaml:"apis"`
	Settings     []MetadataSetting `yaml:"settings"`
}

type MetadataSetting struct {
	Key         string `yaml:"key"`
	Type        string `yaml:"type"`
	Default     string `yaml:"default"`
	Description string `yaml:"description"`
	Required    bool   `yaml:"required"`
}

type Plugin struct {
	Metadata    Metadata
	State       State
	InstallPath string
	StartTime   time.Time
	StopTime    time.Time
	RestartCnt  int
	mu          sync.RWMutex
	manager     *PluginManager
}

func (p *Plugin) GetName() string {
	return p.Metadata.Name
}

func (p *Plugin) GetVersion() string {
	return p.Metadata.Version
}

func (p *Plugin) GetState() State {
	p.mu.RLock()
	defer p.mu.RUnlock()
	return p.State
}

func (p *Plugin) SetState(state State) {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.State = state
}

func (p *Plugin) SetManager(m *PluginManager) {
	p.manager = m
}

func (p *Plugin) GetManager() *PluginManager {
	return p.manager
}

func (p *Plugin) Start() error {
	if p.GetState() == StateRunning {
		return fmt.Errorf("plugin %s is already running", p.Metadata.Name)
	}

	p.SetState(StateStarting)

	if p.manager != nil && p.manager.processManager != nil {
		if err := p.manager.processManager.StartPlugin(p); err != nil {
			p.SetState(StateFailed)
			return fmt.Errorf("failed to start plugin %s: %w", p.Metadata.Name, err)
		}
	}

	p.SetState(StateRunning)
	p.StartTime = time.Now()
	p.RestartCnt = 0

	return nil
}

func (p *Plugin) Stop() error {
	if p.GetState() != StateRunning {
		return fmt.Errorf("plugin %s is not running", p.Metadata.Name)
	}

	p.SetState(StateStopping)

	if p.manager != nil && p.manager.processManager != nil {
		if err := p.manager.processManager.StopPlugin(p); err != nil {
			p.SetState(StateFailed)
			return fmt.Errorf("failed to stop plugin %s: %w", p.Metadata.Name, err)
		}
	}

	p.SetState(StateStopped)
	p.StopTime = time.Now()

	return nil
}

func (p *Plugin) Restart() error {
	if err := p.Stop(); err != nil {
		return err
	}

	p.RestartCnt++

	time.Sleep(100 * time.Millisecond)

	return p.Start()
}

func (p *Plugin) CheckDependencies(coreVersion string) error {
	for _, dep := range p.Metadata.Dependencies {
		if dep.Name == "core" && dep.Version != "" {
			if !isVersionCompatible(coreVersion, dep.Version) {
				return fmt.Errorf("core version %s is not compatible with plugin requirement %s", coreVersion, dep.Version)
			}
		}
	}
	return nil
}

func isVersionCompatible(current, required string) bool {
	return current == required
}

type PluginProcessManager interface {
	StartPlugin(p *Plugin) error
	StopPlugin(p *Plugin) error
}

type PluginManager struct {
	Plugins        map[string]*Plugin
	mu             sync.RWMutex
	processManager PluginProcessManager
}

func NewPluginManager() *PluginManager {
	return &PluginManager{
		Plugins: make(map[string]*Plugin),
	}
}

func (pm *PluginManager) Register(plugin *Plugin) {
	pm.mu.Lock()
	defer pm.mu.Unlock()
	plugin.SetManager(pm)
	pm.Plugins[plugin.Metadata.Name] = plugin
}

func (pm *PluginManager) Unregister(name string) {
	pm.mu.Lock()
	defer pm.mu.Unlock()
	delete(pm.Plugins, name)
}

func (pm *PluginManager) Get(name string) (*Plugin, bool) {
	pm.mu.RLock()
	defer pm.mu.RUnlock()
	plugin, ok := pm.Plugins[name]
	return plugin, ok
}

func (pm *PluginManager) List() []*Plugin {
	pm.mu.RLock()
	defer pm.mu.RUnlock()

	plugins := make([]*Plugin, 0, len(pm.Plugins))
	for _, p := range pm.Plugins {
		plugins = append(plugins, p)
	}
	return plugins
}

func (pm *PluginManager) StartAll() {
	for _, p := range pm.List() {
		if p.GetState() == StateInstalled {
			p.Start()
		}
	}
}

func (pm *PluginManager) StopAll() {
	for _, p := range pm.List() {
		if p.GetState() == StateRunning {
			p.Stop()
		}
	}
}

func (pm *PluginManager) SetProcessManager(ppm PluginProcessManager) {
	pm.mu.Lock()
	defer pm.mu.Unlock()
	pm.processManager = ppm
}
