package plugin

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sync"
)

type PluginSettingConfig interface {
	GetKey() string
	GetValue() string
	SetValue(value string) error
	GetType() string
	GetDefault() string
	GetDescription() string
	IsRequired() bool
}

type PluginSetting struct {
	Key         string `json:"key"`
	Value       string `json:"value"`
	Type        string `json:"type"`
	Default     string `json:"default"`
	Description string `json:"description"`
	Required    bool   `json:"required"`
}

func (s *PluginSetting) GetKey() string {
	return s.Key
}

func (s *PluginSetting) GetValue() string {
	return s.Value
}

func (s *PluginSetting) SetValue(value string) error {
	s.Value = value
	return nil
}

func (s *PluginSetting) GetType() string {
	return s.Type
}

func (s *PluginSetting) GetDefault() string {
	return s.Default
}

func (s *PluginSetting) GetDescription() string {
	return s.Description
}

func (s *PluginSetting) IsRequired() bool {
	return s.Required
}

type ConfigManager struct {
	configDir string
	mu        sync.RWMutex
	settings  map[string]map[string]string
}

func NewConfigManager(configDir string) *ConfigManager {
	return &ConfigManager{
		configDir: configDir,
		settings:  make(map[string]map[string]string),
	}
}

func (cm *ConfigManager) ensureConfigDir(pluginName string) error {
	pluginConfigDir := filepath.Join(cm.configDir, pluginName)
	if _, err := os.Stat(pluginConfigDir); os.IsNotExist(err) {
		if err := os.MkdirAll(pluginConfigDir, 0755); err != nil {
			return fmt.Errorf("failed to create plugin config directory: %w", err)
		}
	}
	return nil
}

func (cm *ConfigManager) GetConfigPath(pluginName string) string {
	return filepath.Join(cm.configDir, pluginName, "config.json")
}

func (cm *ConfigManager) Load(pluginName string) (map[string]string, error) {
	cm.mu.Lock()
	defer cm.mu.Unlock()

	configPath := cm.GetConfigPath(pluginName)

	data, err := os.ReadFile(configPath)
	if err != nil {
		if os.IsNotExist(err) {
			return make(map[string]string), nil
		}
		return nil, fmt.Errorf("failed to read config file: %w", err)
	}

	var settings map[string]string
	if err := json.Unmarshal(data, &settings); err != nil {
		return nil, fmt.Errorf("failed to parse config file: %w", err)
	}

	cm.settings[pluginName] = settings
	return settings, nil
}

func (cm *ConfigManager) Save(pluginName string, settings map[string]string) error {
	cm.mu.Lock()
	defer cm.mu.Unlock()

	if err := cm.ensureConfigDir(pluginName); err != nil {
		return err
	}

	configPath := cm.GetConfigPath(pluginName)

	data, err := json.MarshalIndent(settings, "", "  ")
	if err != nil {
		return fmt.Errorf("failed to marshal settings: %w", err)
	}

	if err := os.WriteFile(configPath, data, 0644); err != nil {
		return fmt.Errorf("failed to write config file: %w", err)
	}

	cm.settings[pluginName] = settings

	return nil
}

func (cm *ConfigManager) Get(pluginName, key string) (string, error) {
	cm.mu.RLock()
	defer cm.mu.RUnlock()

	settings, ok := cm.settings[pluginName]
	if !ok {
		loaded, err := cm.Load(pluginName)
		if err != nil {
			return "", err
		}
		return loaded[key], nil
	}

	return settings[key], nil
}

func (cm *ConfigManager) Set(pluginName, key, value string) error {
	cm.mu.Lock()
	defer cm.mu.Unlock()

	settings, ok := cm.settings[pluginName]
	if !ok {
		loaded, err := cm.Load(pluginName)
		if err != nil {
			return err
		}
		settings = loaded
	}

	settings[key] = value

	return cm.Save(pluginName, settings)
}

func (cm *ConfigManager) Delete(pluginName, key string) error {
	cm.mu.Lock()
	defer cm.mu.Unlock()

	settings, ok := cm.settings[pluginName]
	if !ok {
		loaded, err := cm.Load(pluginName)
		if err != nil {
			return err
		}
		settings = loaded
	}

	delete(settings, key)

	return cm.Save(pluginName, settings)
}

func (cm *ConfigManager) GetSettings(pluginName string) (map[string]string, error) {
	cm.mu.RLock()
	settings, ok := cm.settings[pluginName]
	cm.mu.RUnlock()

	if ok {
		return settings, nil
	}

	return cm.Load(pluginName)
}

func (cm *ConfigManager) MergeDefaults(pluginName string, defaults []MetadataSetting) (map[string]string, error) {
	cm.mu.Lock()
	defer cm.mu.Unlock()

	settings, err := cm.Load(pluginName)
	if err != nil {
		return nil, err
	}

	for _, def := range defaults {
		if _, exists := settings[def.Key]; !exists {
			settings[def.Key] = def.Default
		}
	}

	if err := cm.Save(pluginName, settings); err != nil {
		return nil, err
	}

	return settings, nil
}
