package models

import (
	"time"
)

type User struct {
	ID          uint      `gorm:"primaryKey;autoIncrement"`
	Username    string    `gorm:"uniqueIndex;size:255"`
	Email       string    `gorm:"uniqueIndex;size:255"`
	Password    string    `gorm:"size:255"`
	Nickname    string    `gorm:"size:255"`
	Avatar      string    `gorm:"size:255"`
	Role        string    `gorm:"size:50;default:author"`
	Description string    `gorm:"type:text"`
	CreatedAt   time.Time `gorm:"autoCreateTime"`
	UpdatedAt   time.Time `gorm:"autoUpdateTime"`
}

func (User) TableName() string {
	return "users"
}
