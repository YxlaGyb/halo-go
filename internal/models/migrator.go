package models

import (
	"gorm.io/gorm"

	"openolah/internal/auth"
	"openolah/internal/snapshot"
)

func AutoMigrate(db *gorm.DB) error {
	return db.AutoMigrate(
		&User{},
		&Category{},
		&Tag{},
		&Post{},
		&Page{},
		&MediaFile{},
		&PostCategory{},
		&PostTag{},
		&Setting{},
		&Menu{},
		&MenuItem{},
		&Comment{},
		&auth.Role{},
		&auth.RoleBinding{},
		&snapshot.Snapshot{},
		&ConfigMap{},
		&Secret{},
		&AnnotationSetting{},
		&Counter{},
		&AuthProvider{},
	)
}
