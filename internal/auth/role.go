package auth

import (
	"time"

	"gorm.io/gorm"
)

type Role struct {
	ID          uint           `gorm:"primaryKey" json:"id"`
	Name        string         `gorm:"size:50;uniqueIndex" json:"name"`
	Description string         `gorm:"size:255" json:"description"`
	Permissions string         `gorm:"type:json" json:"permissions"`
	CreatedAt   time.Time      `json:"created_at"`
	UpdatedAt   time.Time      `json:"updated_at"`
	DeletedAt   gorm.DeletedAt `gorm:"index" json:"-"`
}

type RoleBinding struct {
	ID        uint           `gorm:"primaryKey" json:"id"`
	RoleID    uint           `gorm:"index" json:"role_id"`
	UserID    uint           `gorm:"index" json:"user_id"`
	UserType  string         `gorm:"size:20;default:'user'" json:"user_type"`
	CreatedAt time.Time      `json:"created_at"`
	UpdatedAt time.Time      `json:"updated_at"`
	DeletedAt gorm.DeletedAt `gorm:"index" json:"-"`
	Role      Role           `gorm:"foreignKey:RoleID" json:"role,omitempty"`
}

func (Role) TableName() string {
	return "roles"
}

func (RoleBinding) TableName() string {
	return "role_bindings"
}
