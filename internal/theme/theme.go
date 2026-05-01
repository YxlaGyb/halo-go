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

// LoadSettingsYaml loads the settings.yaml file for the theme
func (t *Theme) LoadSettingsYaml() (map[string]interface{}, error) {
	settingsPath := filepath.Join(t.InstallPath, "settings.yaml")
	data, err := os.ReadFile(settingsPath)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, nil // settings.yaml is optional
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

type ThemeLoader struct {
	themeDir string
	manager  *ThemeManager
}

func NewThemeLoader(themeDir string, manager *ThemeManager) *ThemeLoader {
	return &ThemeLoader{
		themeDir: themeDir,
		manager:  manager,
	}
}

func (tl *ThemeLoader) LoadFromFile(themePath string) (*Theme, error) {
	metaPath := filepath.Join(themePath, ThemeMetaFile)

	data, err := os.ReadFile(metaPath)
	if err != nil {
		return nil, fmt.Errorf("failed to read theme.yaml: %w", err)
	}

	var metadata Metadata
	if err := yaml.Unmarshal(data, &metadata); err != nil {
		return nil, fmt.Errorf("failed to parse theme.yaml: %w", err)
	}

	if err := tl.validateMetadata(&metadata); err != nil {
		return nil, fmt.Errorf("invalid theme metadata: %w", err)
	}

	// Initialize settings with defaults from metadata
	settings := make(map[string]string)
	for _, setting := range metadata.Settings {
		settings[setting.Key] = setting.Default
	}

	theme := &Theme{
		Metadata:    metadata,
		InstallPath: themePath,
		Active:      false,
		Settings:    settings,
	}

	return theme, nil
}

func (tl *ThemeLoader) Load(name string) (*Theme, error) {
	themePath := filepath.Join(tl.themeDir, name)

	info, err := os.Stat(themePath)
	if err != nil {
		return nil, fmt.Errorf("theme directory not found: %w", err)
	}

	if !info.IsDir() {
		return nil, fmt.Errorf("theme path is not a directory")
	}

	return tl.LoadFromFile(themePath)
}

func (tl *ThemeLoader) LoadAll() ([]*Theme, error) {
	entries, err := os.ReadDir(tl.themeDir)
	if err != nil {
		return nil, fmt.Errorf("failed to read theme directory: %w", err)
	}

	var themes []*Theme

	for _, entry := range entries {
		if !entry.IsDir() {
			continue
		}

		themePath := filepath.Join(tl.themeDir, entry.Name())

		loadedTheme, err := tl.LoadFromFile(themePath)
		if err != nil {
			fmt.Printf("Failed to load theme %s: %v\n", entry.Name(), err)
			continue
		}

		tl.manager.Register(loadedTheme)
		themes = append(themes, loadedTheme)
	}

	return themes, nil
}

func (tl *ThemeLoader) Install(name string) (*Theme, error) {
	existing, ok := tl.manager.Get(name)
	if ok {
		return existing, nil
	}

	theme, err := tl.Load(name)
	if err != nil {
		return nil, err
	}

	tl.manager.Register(theme)

	return theme, nil
}

func (tl *ThemeLoader) Uninstall(name string) error {
	theme, ok := tl.manager.Get(name)
	if !ok {
		return fmt.Errorf("theme %s not found", name)
	}

	if theme.IsActive() {
		return fmt.Errorf("cannot uninstall active theme, please switch to another theme first")
	}

	tl.manager.Unregister(name)

	return nil
}

func (tl *ThemeLoader) validateMetadata(metadata *Metadata) error {
	if metadata.Name == "" {
		return fmt.Errorf("theme name is required")
	}

	if metadata.Version == "" {
		return fmt.Errorf("theme version is required")
	}

	return nil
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
		// Try to activate fuwari theme first, fallback to default or first available
		if globalThemeManager.ActiveTheme == nil {
			if fuwari, ok := globalThemeManager.Get("fuwari"); ok {
				globalThemeManager.SetActiveTheme(fuwari.Metadata.Name)
			} else if def, ok := globalThemeManager.Get("default"); ok {
				globalThemeManager.SetActiveTheme(def.Metadata.Name)
			} else if len(globalThemeManager.Themes) > 0 {
				// Get first theme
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
