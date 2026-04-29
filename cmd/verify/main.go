package main

import (
	"database/sql"
	"fmt"
	"log"

	_ "github.com/mattn/go-sqlite3"
)

func main() {
	db, err := sql.Open("sqlite3", "openolah.db")
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()

	tables, err := db.Query("SELECT name FROM sqlite_master WHERE type='table' ORDER BY name;")
	if err != nil {
		log.Fatal(err)
	}
	defer tables.Close()

	fmt.Println("Database tables created successfully:")
	var tableName string
	for tables.Next() {
		err = tables.Scan(&tableName)
		if err != nil {
			log.Fatal(err)
		}
		fmt.Printf("  - %s\n", tableName)
	}
}
