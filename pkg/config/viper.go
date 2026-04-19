package config

import (
	"log"

	"github.com/spf13/viper"
)

type Config struct {
	Server  ServerConfig  `mapstructure:"server"`
	Spring  SpringConfig  `mapstructure:"spring"`
	Logging LoggingConfig `mapstructure:"logging"`
	Debug   DebugConfig   `mapstructure:"debug"`
}

type ServerConfig struct {
	Port int    `mapstructure:"port"`
	Mode string `mapstructure:"mode"`
}

type SpringConfig struct {
	Datasource DatasourceConfig `mapstructure:"datasource"`
	Redis      RedisConfig      `mapstructure:"redis"`
}

type DatasourceConfig struct {
	Url             string `mapstructure:"url"`
	DriverClassName string `mapstructure:"driver-class-name"`
}

type RedisConfig struct {
	Host string `mapstructure:"host"`
	Port int    `mapstructure:"port"`
}

type LoggingConfig struct {
	Level struct {
		Root string `mapstructure:"root"`
	} `mapstructure:"level"`
	File struct {
		Name string `mapstructure:"name"`
	} `mapstructure:"file"`
}

type DebugConfig struct {
	Enabled    bool `mapstructure:"enabled"`
	ErrorsOnly bool `mapstructure:"errors_only"`
}

func NewConfig() (*Config, error) {
	viper.SetConfigName("application")
	viper.SetConfigType("yaml")
	viper.AddConfigPath("configs/")
	viper.AddConfigPath(".")
	viper.AddConfigPath("data/")
	
	viper.AutomaticEnv()

	if err := viper.ReadInConfig(); err != nil {
		log.Fatalf("Error reading config file, %s", err)
		return nil, err
	}

	log.Printf("Config file used: %s", viper.ConfigFileUsed())

	var config Config
	if err := viper.Unmarshal(&config); err != nil {
		log.Fatalf("Unable to decode into struct, %v", err)
		return nil, err
	}

	log.Printf("Config loaded: Debug.Enabled=%v, Debug.ErrorsOnly=%v", config.Debug.Enabled, config.Debug.ErrorsOnly)

	return &config, nil
}
