package main

import (
	"fmt"
	"log"

	"github.com/spf13/viper"
)

type Config struct {
	Server  ServerConfig  `mapstructure:"server"`
	Spring  SpringConfig  `mapstructure:"spring"`
	Logging LoggingConfig `mapstructure:"logging"`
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

func main() {
	viper.SetConfigName("application")
	viper.SetConfigType("yaml")
	viper.AddConfigPath("configs/")
	viper.AddConfigPath(".")
	
	viper.AutomaticEnv()

	if err := viper.ReadInConfig(); err != nil {
		log.Fatalf("Error reading config file, %s", err)
	}

	var config Config
	if err := viper.Unmarshal(&config); err != nil {
		log.Fatalf("Unable to decode into struct, %v", err)
	}

	fmt.Printf("Driver Class Name: '%s'\n", config.Spring.Datasource.DriverClassName)
	fmt.Printf("URL: '%s'\n", config.Spring.Datasource.Url)
	fmt.Printf("Server Port: %d\n", config.Server.Port)
	fmt.Printf("Server Mode: %s\n", config.Server.Mode)
}
