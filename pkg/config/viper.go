package config

import (
	"log"
	"strings"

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

type DebugConfig struct {
	ErrorsOnly bool `mapstructure:"errors_only"`
}

type LoggingConfig struct {
	Level struct {
		Root string `mapstructure:"root"`
	} `mapstructure:"level"`
	File struct {
		Name string `mapstructure:"name"`
	} `mapstructure:"file"`
}

func NewConfig() (*Config, error) {
	viper.SetConfigName("application")
	viper.SetConfigType("yaml")
	viper.AddConfigPath("configs/")
	viper.AddConfigPath(".")

	// Set environment variable prefix and replace separators
	viper.SetEnvPrefix("")
	viper.SetEnvKeyReplacer(strings.NewReplacer(".", "_", "-", "_"))
	viper.AutomaticEnv()

	// Bind specific environment variables for Spring Boot compatibility
	viper.BindEnv("spring.datasource.url", "SPRING_DATASOURCE_URL")
	viper.BindEnv("spring.datasource.driver-class-name", "SPRING_DATASOURCE_DRIVER_CLASS_NAME")
	viper.BindEnv("server.port", "SERVER_PORT")
	viper.BindEnv("server.mode", "SERVER_MODE")
	viper.BindEnv("logging.level.root", "LOGGING_LEVEL_ROOT")

	if err := viper.ReadInConfig(); err != nil {
		log.Printf("Warning: Error reading config file, %s", err)
	}

	var config Config
	if err := viper.Unmarshal(&config); err != nil {
		log.Fatalf("Unable to decode into struct, %v", err)
		return nil, err
	}

	// Override with environment variables if set
	if url := viper.GetString("SPRING_DATASOURCE_URL"); url != "" {
		config.Spring.Datasource.Url = url
	}
	if driver := viper.GetString("SPRING_DATASOURCE_DRIVER_CLASS_NAME"); driver != "" {
		config.Spring.Datasource.DriverClassName = driver
	}
	if port := viper.GetInt("SERVER_PORT"); port != 0 {
		config.Server.Port = port
	}
	if mode := viper.GetString("SERVER_MODE"); mode != "" {
		config.Server.Mode = mode
	}

	return &config, nil
}
