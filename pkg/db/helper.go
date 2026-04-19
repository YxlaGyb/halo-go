package db

import (
	"gorm.io/driver/mysql"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

func connectWithDSN(dbType, dsn string) (*gorm.DB, error) {
	var dialector gorm.Dialector

	switch dbType {
	case "mysql":
		dialector = mysql.Open(dsn)
	case "postgresql", "postgres":
		dialector = postgres.Open(dsn)
	default:
		return nil, NewConnectionError(dbType, "connect", 
			&ConnectionError{DBType: dbType, Op: "unsupported_dialect"})
	}

	db, err := gorm.Open(dialector, &gorm.Config{
		Logger: logger.Default.LogMode(logger.Info),
	})
	if err != nil {
		return nil, NewConnectionError(dbType, "connect", err)
	}

	return db, nil
}

func testConnectionWithDSN(dbType, dsn string) error {
	db, err := connectWithDSN(dbType, dsn)
	if err != nil {
		return err
	}

	sqlDB, err := db.DB()
	if err != nil {
		return NewConnectionError(dbType, "get_db", err)
	}
	defer sqlDB.Close()

	if err := sqlDB.Ping(); err != nil {
		return NewConnectionError(dbType, "ping", err)
	}

	return nil
}
