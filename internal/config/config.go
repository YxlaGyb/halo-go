package config

import (
	"fmt"
	"os"
	"time"

	"gopkg.in/yaml.v3"
)

type Config struct {
	Cache  CacheConfig  `yaml:"cache"`
	Debug  DebugConfig  `yaml:"debug"`
	Server ServerConfig `yaml:"server"`
}

type DebugConfig struct {
	Enabled      bool `yaml:"enabled"`
	ErrorsOnly   bool `yaml:"errors_only"`
}

type ServerConfig struct {
	Mode string `yaml:"mode"`
	Port int    `yaml:"port"`
}

type CacheConfig struct {
	Type       string      `yaml:"type"`
	DefaultTTL int         `yaml:"default_ttl"`
	Redis      RedisConfig `yaml:"redis"`
}

type RedisConfig struct {
	Addr     string `yaml:"addr"`
	Password string `yaml:"password"`
	DB       int    `yaml:"db"`
}

var cfg *Config

func Load(configPath string) (*Config, error) {
	cfg = &Config{
		Debug: DebugConfig{
			Enabled:    false,
			ErrorsOnly: false,
		},
		Server: ServerConfig{
			Mode: "release",
			Port: 8090,
		},
	}
	
	if configPath == "" {
		return cfg, nil
	}
	
	data, err := os.ReadFile(configPath)
	if err != nil {
		return cfg, nil
	}

	if err := yaml.Unmarshal(data, cfg); err != nil {
		return nil, fmt.Errorf("failed to parse config file: %w", err)
	}

	return cfg, nil
}

func Get() *Config {
	return cfg
}

func (c *CacheConfig) GetDefaultTTL() time.Duration {
	if c.DefaultTTL <= 0 {
		return 5 * time.Minute
	}
	return time.Duration(c.DefaultTTL) * time.Second
}
