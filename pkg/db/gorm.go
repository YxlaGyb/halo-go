package db

import (
	"fmt"

	"openolah/pkg/config"
	"go.uber.org/zap"
	"gorm.io/driver/mysql"
	"gorm.io/driver/postgres"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

func NewDB(cfg *config.Config, log *zap.Logger) (*gorm.DB, error) {
	var dialector gorm.Dialector

	log.Info("Database driver class name", zap.String("driver", cfg.Spring.Datasource.DriverClassName))
	log.Info("Database URL", zap.String("url", cfg.Spring.Datasource.Url))

	switch cfg.Spring.Datasource.DriverClassName {
	case "mysql":
		dialector = mysql.Open(cfg.Spring.Datasource.Url)
	case "postgresql", "postgres":
		dialector = postgres.Open(cfg.Spring.Datasource.Url)
	case "sqlite", "":
		dbPath := "./data/openolah.db"
		if cfg.Spring.Datasource.Url != "" {
			dbPath = cfg.Spring.Datasource.Url
		}
		dialector = sqlite.Open(dbPath)
	default:
		return nil, fmt.Errorf("unsupported database driver: %s", cfg.Spring.Datasource.DriverClassName)
	}

	db, err := gorm.Open(dialector, &gorm.Config{
		Logger: logger.Default.LogMode(logger.Info), // Matches JPA show-sql behavior
	})

	if err != nil {
		log.Error("failed to connect database", zap.Error(err))
		return nil, err
	}

	return db, nil
}
