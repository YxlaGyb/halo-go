package db

import (
	"fmt"
	"time"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

type PostgreSQLConnector struct {
	config DatabaseConfig
}

func NewPostgreSQLConnector(config DatabaseConfig) *PostgreSQLConnector {
	return &PostgreSQLConnector{config: config}
}

func (c *PostgreSQLConnector) Connect() (*gorm.DB, error) {
	dsn := c.buildDSN()

	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{
		Logger: logger.Default.LogMode(logger.Info),
	})
	if err != nil {
		return nil, NewConnectionError("postgresql", "connect", err)
	}

	if err := c.configurePool(db); err != nil {
		return nil, NewConnectionError("postgresql", "configure_pool", err)
	}

	return db, nil
}

func (c *PostgreSQLConnector) TestConnection() error {
	testConfig := c.config
	testConfig.Database = "postgres"

	testConnector := NewPostgreSQLConnector(testConfig)
	db, err := testConnector.Connect()
	if err != nil {
		return err
	}

	sqlDB, err := db.DB()
	if err != nil {
		return NewConnectionError("postgresql", "get_db", err)
	}
	defer sqlDB.Close()

	if err := sqlDB.Ping(); err != nil {
		return NewConnectionError("postgresql", "ping", err)
	}

	return nil
}

func (c *PostgreSQLConnector) CreateDatabase() error {
	testConfig := c.config
	testConfig.Database = "postgres"

	testConnector := NewPostgreSQLConnector(testConfig)
	db, err := testConnector.Connect()
	if err != nil {
		return err
	}

	sqlDB, err := db.DB()
	if err != nil {
		return NewConnectionError("postgresql", "get_db", err)
	}
	defer sqlDB.Close()

	var exists bool
	checkSQL := fmt.Sprintf(
		"SELECT EXISTS(SELECT 1 FROM pg_database WHERE datname = '%s')",
		c.config.Database,
	)
	if err := sqlDB.QueryRow(checkSQL).Scan(&exists); err != nil {
		return NewConnectionError("postgresql", "check_database", err)
	}

	if !exists {
		createSQL := fmt.Sprintf("CREATE DATABASE %s", c.config.Database)
		if _, err := sqlDB.Exec(createSQL); err != nil {
			return NewConnectionError("postgresql", "create_database", err)
		}
	}

	return nil
}

func (c *PostgreSQLConnector) buildDSN() string {
	sslMode := c.config.SSLMode
	if sslMode == "" {
		sslMode = "disable"
	}

	return fmt.Sprintf(
		"host=%s user=%s password=%s dbname=%s port=%d sslmode=%s TimeZone=Asia/Shanghai",
		c.config.Host,
		c.config.Username,
		c.config.Password,
		c.config.Database,
		c.config.Port,
		sslMode,
	)
}

func (c *PostgreSQLConnector) configurePool(db *gorm.DB) error {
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
