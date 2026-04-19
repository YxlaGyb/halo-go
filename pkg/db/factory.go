package db

import (
	"fmt"

	"gorm.io/gorm"
)

func NewDatabaseConnector(config DatabaseConfig) (DatabaseConnector, error) {
	if err := config.Validate(); err != nil {
		return nil, fmt.Errorf("invalid database config: %w", err)
	}

	switch config.Type {
	case "sqlite":
		return NewSQLiteConnector(config), nil
	case "mysql":
		return NewMySQLConnector(config), nil
	case "postgresql", "postgres":
		return NewPostgreSQLConnector(config), nil
	default:
		return nil, fmt.Errorf("unsupported database type: %s", config.Type)
	}
}

func NewDatabaseConnectorFromDSN(dbType, dsn string) (DatabaseConnector, error) {
	switch dbType {
	case "sqlite":
		return NewSQLiteConnector(DatabaseConfig{
			Type:     "sqlite",
			FilePath: dsn,
		}), nil
	case "mysql":
		return &mysqlDSNConnector{dsn: dsn}, nil
	case "postgresql", "postgres":
		return &postgresDSNConnector{dsn: dsn}, nil
	default:
		return nil, fmt.Errorf("unsupported database type: %s", dbType)
	}
}

type mysqlDSNConnector struct {
	dsn string
}

func (c *mysqlDSNConnector) Connect() (*gorm.DB, error) {
	return connectWithDSN("mysql", c.dsn)
}

func (c *mysqlDSNConnector) TestConnection() error {
	return testConnectionWithDSN("mysql", c.dsn)
}

func (c *mysqlDSNConnector) CreateDatabase() error {
	return nil
}

type postgresDSNConnector struct {
	dsn string
}

func (c *postgresDSNConnector) Connect() (*gorm.DB, error) {
	return connectWithDSN("postgresql", c.dsn)
}

func (c *postgresDSNConnector) TestConnection() error {
	return testConnectionWithDSN("postgresql", c.dsn)
}

func (c *postgresDSNConnector) CreateDatabase() error {
	return nil
}
