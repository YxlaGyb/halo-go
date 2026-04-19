package db

import (
	"fmt"

	"gorm.io/gorm"
)

type DatabaseConnector interface {
	Connect() (*gorm.DB, error)
	TestConnection() error
	CreateDatabase() error
}

type DatabaseConfig struct {
	Type     string
	Host     string
	Port     int
	Username string
	Password string
	Database string
	SSLMode  string
	FilePath string

	MaxIdleConns int
	MaxOpenConns int
	ConnMaxLife  int
}

func (c *DatabaseConfig) Validate() error {
	if c.Type == "" {
		return fmt.Errorf("database type is required")
	}

	switch c.Type {
	case "mysql", "postgresql", "postgres":
		if c.Host == "" {
			return fmt.Errorf("host is required for %s", c.Type)
		}
		if c.Port == 0 {
			return fmt.Errorf("port is required for %s", c.Type)
		}
		if c.Database == "" {
			return fmt.Errorf("database name is required for %s", c.Type)
		}
	case "sqlite":
		if c.FilePath == "" {
			return fmt.Errorf("file path is required for sqlite")
		}
	default:
		return fmt.Errorf("unsupported database type: %s", c.Type)
	}

	return nil
}

type ConnectionError struct {
	DBType string
	Op     string
	Err    error
}

func (e *ConnectionError) Error() string {
	return fmt.Sprintf("database %s connection error during %s: %v", e.DBType, e.Op, e.Err)
}

func (e *ConnectionError) Unwrap() error {
	return e.Err
}

func NewConnectionError(dbType, op string, err error) error {
	return &ConnectionError{
		DBType: dbType,
		Op:     op,
		Err:    err,
	}
}
