package theme

import (
	"fmt"
	"os"
	"path/filepath"

	"gopkg.in/yaml.v3"
)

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
