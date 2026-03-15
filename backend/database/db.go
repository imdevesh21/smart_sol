// This file handles the PostgreSQL database connection
// It creates a reusable global DB instance for the entire backend

package database

import (
	"database/sql"
	"log"

	_ "github.com/lib/pq"
)

var DB *sql.DB

func ConnectDB() {

	// PostgreSQL connection string
	connStr := "user=postgres password=postgres123 dbname=watch_health sslmode=disable"

	db, err := sql.Open("postgres", connStr)

	if err != nil {
		log.Fatal("Failed to connect to database:", err)
	}

	DB = db

	log.Println("PostgreSQL connected successfully")
}
