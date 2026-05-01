package theme

import (
	"fmt"
	"os"
	"path/filepath"
	"sync"

	"gopkg.in/yaml.v3"
)

const ThemeMetaFile = "theme.yaml"

type ThemeSetting struct {
	Key         string `yaml:"key"`
	Type        string `yaml:"type"`
	Default     string `yaml:"default"`
	Description string `yaml:"description"`
	Required    bool   `yaml:"required"`
}

type Metadata struct {
	Name        string         `yaml:"name"`
	Version     string         `yaml:"version"`
	Description string         `yaml:"description"`
	Author      string         `yaml:"author"`
	Preview     string         `yaml:"preview"`
	Settings    []ThemeSetting `yaml:"settings"`
}

type Theme struct {
	Metadata    Metadata
	InstallPath string
	Active      bool
	Settings    map[string]string
	mu          sync.RWMutex
}

func (t *Theme) GetName() string {
	return t.Metadata.Name
}

func (t *Theme) GetVersion() string {
	return t.Metadata.Version
}

func (t *Theme) IsActive() bool {
	t.mu.RLock()
	defer t.mu.RUnlock()
	return t.Active
}

func (t *Theme) SetActive(active bool) {
	t.mu.Lock()
	defer t.mu.Unlock()
	t.Active = active
}

func (t *Theme) GetTemplatePath() string {
	return filepath.Join(t.InstallPath, "templates")
}

func (t *Theme) GetStaticPath() string {
	return filepath.Join(t.InstallPath, "static")
}

func (t *Theme) GetConfigPath() string {
	return filepath.Join(t.InstallPath, "config")
}

func (t *Theme) LoadSettingsYaml() (map[string]interface{}, error) {
	settingsPath := filepath.Join(t.InstallPath, "settings.yaml")
	data, err := os.ReadFile(settingsPath)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, nil
		}
		return nil, fmt.Errorf("failed to read settings.yaml: %w", err)
	}

	var settings map[string]interface{}
	if err := yaml.Unmarshal(data, &settings); err != nil {
		return nil, fmt.Errorf("failed to parse settings.yaml: %w", err)
	}

	return settings, nil
}

type ThemeManager struct {
	Themes      map[string]*Theme
	ActiveTheme *Theme
	mu          sync.RWMutex
	themeDir    string
}

func NewThemeManager(themeDir string) *ThemeManager {
	return &ThemeManager{
		Themes:   make(map[string]*Theme),
		themeDir: themeDir,
	}
}

func (tm *ThemeManager) Register(theme *Theme) {
	tm.mu.Lock()
	defer tm.mu.Unlock()
	theme.SetManager(tm)
	tm.Themes[theme.Metadata.Name] = theme
}

func (tm *ThemeManager) Unregister(name string) {
	tm.mu.Lock()
	defer tm.mu.Unlock()
	delete(tm.Themes, name)
}

func (tm *ThemeManager) Get(name string) (*Theme, bool) {
	tm.mu.RLock()
	defer tm.mu.RUnlock()
	theme, ok := tm.Themes[name]
	return theme, ok
}

func (tm *ThemeManager) List() []*Theme {
	tm.mu.RLock()
	defer tm.mu.RUnlock()

	themes := make([]*Theme, 0, len(tm.Themes))
	for _, t := range tm.Themes {
		themes = append(themes, t)
	}
	return themes
}

func (tm *ThemeManager) GetActiveTheme() *Theme {
	tm.mu.RLock()
	defer tm.mu.RUnlock()
	return tm.ActiveTheme
}

func (tm *ThemeManager) SetActiveTheme(name string) error {
	tm.mu.Lock()
	defer tm.mu.Unlock()

	theme, ok := tm.Themes[name]
	if !ok {
		return fmt.Errorf("theme %s not found", name)
	}

	if tm.ActiveTheme != nil {
		tm.ActiveTheme.SetActive(false)
	}

	theme.SetActive(true)
	tm.ActiveTheme = theme

	return nil
}

func (tm *ThemeManager) GetThemeDir() string {
	return tm.themeDir
}

func (tm *ThemeManager) SetThemeDir(dir string) {
	tm.mu.Lock()
	defer tm.mu.Unlock()
	tm.themeDir = dir
}

func (t *Theme) SetManager(m *ThemeManager) {
}

func (t *Theme) GetManager() *ThemeManager {
	return nil
}

var globalThemeManager *ThemeManager

func InitThemeManager(themeDir string) *ThemeManager {
	if globalThemeManager == nil {
		globalThemeManager = NewThemeManager(themeDir)
		loader := NewThemeLoader(themeDir, globalThemeManager)
		loader.LoadAll()
		if globalThemeManager.ActiveTheme == nil {
			if fuwari, ok := globalThemeManager.Get("fuwari"); ok {
				globalThemeManager.SetActiveTheme(fuwari.Metadata.Name)
			} else if def, ok := globalThemeManager.Get("default"); ok {
				globalThemeManager.SetActiveTheme(def.Metadata.Name)
			} else if len(globalThemeManager.Themes) > 0 {
				for _, t := range globalThemeManager.Themes {
					globalThemeManager.SetActiveTheme(t.Metadata.Name)
					break
				}
			}
		}
	}
	return globalThemeManager
}

func GetThemeManager() *ThemeManager {
	return globalThemeManager
}
