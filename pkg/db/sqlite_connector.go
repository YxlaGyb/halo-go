package db

import (
	"os"
	"path/filepath"
	"time"

	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

type SQLiteConnector struct {
	config DatabaseConfig
}

func NewSQLiteConnector(config DatabaseConfig) *SQLiteConnector {
	return &SQLiteConnector{config: config}
}

func (c *SQLiteConnector) Connect() (*gorm.DB, error) {
	if err := c.ensureDirectory(); err != nil {
		return nil, NewConnectionError("sqlite", "ensure_directory", err)
	}

	db, err := gorm.Open(sqlite.Open(c.config.FilePath), &gorm.Config{
		Logger: logger.Default.LogMode(logger.Info),
	})
	if err != nil {
		return nil, NewConnectionError("sqlite", "connect", err)
	}

	if err := c.configurePool(db); err != nil {
		return nil, NewConnectionError("sqlite", "configure_pool", err)
	}

	return db, nil
}

func (c *SQLiteConnector) TestConnection() error {
	db, err := c.Connect()
	if err != nil {
		return err
	}

	sqlDB, err := db.DB()
	if err != nil {
		return NewConnectionError("sqlite", "get_db", err)
	}
	defer sqlDB.Close()

	if err := sqlDB.Ping(); err != nil {
		return NewConnectionError("sqlite", "ping", err)
	}

	return nil
}

func (c *SQLiteConnector) CreateDatabase() error {
	return c.ensureDirectory()
}

func (c *SQLiteConnector) ensureDirectory() error {
	dir := filepath.Dir(c.config.FilePath)
	if dir == "" || dir == "." {
		return nil
	}

	if err := os.MkdirAll(dir, 0755); err != nil {
		return NewConnectionError("sqlite", "create_directory", err)
	}

	return nil
}

func (c *SQLiteConnector) configurePool(db *gorm.DB) error {
	sqlDB, err := db.DB()
	if err != nil {
		return err
	}

	maxIdleConns := c.config.MaxIdleConns
	if maxIdleConns == 0 {
		maxIdleConns = 10
	}

	maxOpenConns := c.config.MaxOpenConns
	if maxOpenConns == 0 {
		maxOpenConns = 100
	}

	connMaxLife := c.config.ConnMaxLife
	if connMaxLife == 0 {
		connMaxLife = 3600
	}

	sqlDB.SetMaxIdleConns(maxIdleConns)
	sqlDB.SetMaxOpenConns(maxOpenConns)
	sqlDB.SetConnMaxLifetime(time.Duration(connMaxLife) * time.Second)

	return nil
}
