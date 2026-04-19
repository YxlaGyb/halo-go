package db

import (
	"fmt"
	"time"

	"gorm.io/driver/mysql"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

type MySQLConnector struct {
	config DatabaseConfig
}

func NewMySQLConnector(config DatabaseConfig) *MySQLConnector {
	return &MySQLConnector{config: config}
}

func (c *MySQLConnector) Connect() (*gorm.DB, error) {
	dsn := c.buildDSN()

	db, err := gorm.Open(mysql.Open(dsn), &gorm.Config{
		Logger: logger.Default.LogMode(logger.Info),
	})
	if err != nil {
		return nil, NewConnectionError("mysql", "connect", err)
	}

	if err := c.configurePool(db); err != nil {
		return nil, NewConnectionError("mysql", "configure_pool", err)
	}

	return db, nil
}

func (c *MySQLConnector) TestConnection() error {
	testConfig := c.config
	testConfig.Database = "mysql"

	testConnector := NewMySQLConnector(testConfig)
	db, err := testConnector.Connect()
	if err != nil {
		return err
	}

	sqlDB, err := db.DB()
	if err != nil {
		return NewConnectionError("mysql", "get_db", err)
	}
	defer sqlDB.Close()

	if err := sqlDB.Ping(); err != nil {
		return NewConnectionError("mysql", "ping", err)
	}

	return nil
}

func (c *MySQLConnector) CreateDatabase() error {
	testConfig := c.config
	testConfig.Database = "mysql"

	testConnector := NewMySQLConnector(testConfig)
	db, err := testConnector.Connect()
	if err != nil {
		return err
	}

	sqlDB, err := db.DB()
	if err != nil {
		return NewConnectionError("mysql", "get_db", err)
	}
	defer sqlDB.Close()

	createSQL := fmt.Sprintf(
		"CREATE DATABASE IF NOT EXISTS `%s` CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci",
		c.config.Database,
	)

	if _, err := sqlDB.Exec(createSQL); err != nil {
		return NewConnectionError("mysql", "create_database", err)
	}

	return nil
}

func (c *MySQLConnector) buildDSN() string {
	return fmt.Sprintf("%s:%s@tcp(%s:%d)/%s?charset=utf8mb4&parseTime=True&loc=Local",
		c.config.Username,
		c.config.Password,
		c.config.Host,
		c.config.Port,
		c.config.Database,
	)
}

func (c *MySQLConnector) configurePool(db *gorm.DB) error {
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
