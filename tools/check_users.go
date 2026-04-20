package main

import (
	"fmt"

	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
)

type User struct {
	ID          uint   `gorm:"primaryKey"`
	Name        string `gorm:"uniqueIndex;size:255"`
	Username    string `gorm:"size:255"`
	Email       string `gorm:"size:255"`
	Password    string `gorm:"size:255"`
	DisplayName string `gorm:"size:255"`
	Role        string `gorm:"size:255"`
}

func main() {
	db, err := gorm.Open(sqlite.Open("./data/openolah.db"), &gorm.Config{})
	if err != nil {
		fmt.Println("Failed to open database:", err)
		return
	}

	var tables []string
	db.Raw("SELECT name FROM sqlite_master WHERE type='table'").Scan(&tables)
	fmt.Println("Tables in database:", tables)

	fmt.Println("\n--- Checking users table schema ---")
	var columns []struct {
		CID        int
		Name       string
		Type       string
		NotNull    int
		DefaultVal interface{}
		PK         int
	}
	db.Raw("PRAGMA table_info(users)").Scan(&columns)
	for _, col := range columns {
		fmt.Printf("Column: %s, Type: %s\n", col.Name, col.Type)
	}

	fmt.Println("\n--- Checking users table ---")
	var users []User
	if err := db.Table("users").Find(&users).Error; err != nil {
		fmt.Println("Failed to query users:", err)
		return
	}

	fmt.Printf("Found %d users:\n", len(users))
	for _, u := range users {
		fmt.Println("\n--- User ---")
		fmt.Printf("ID: %d\n", u.ID)
		fmt.Printf("Name: %s\n", u.Name)
		fmt.Printf("Username: %s\n", u.Username)
		fmt.Printf("Email: %s\n", u.Email)
		fmt.Printf("DisplayName: %s\n", u.DisplayName)
		fmt.Printf("Role: %s\n", u.Role)
		fmt.Printf("Password hash length: %d\n", len(u.Password))
		if len(u.Password) > 0 {
			fmt.Printf("Password hash prefix: %s...\n", u.Password[:20])
		}
	}

	fmt.Println("\n--- Checking extension_resources table ---")
	var extRecords []struct {
		Name string
		Data string
	}
	if err := db.Table("extension_resources").Where("name LIKE ?", "%User%").Find(&extRecords).Error; err != nil {
		fmt.Println("Failed to query extension_resources:", err)
		return
	}

	fmt.Printf("Found %d user records in extension_resources:\n", len(extRecords))
	for _, r := range extRecords {
		fmt.Printf("Name: %s\n", r.Name)
		fmt.Printf("Data length: %d\n", len(r.Data))
	}
}
