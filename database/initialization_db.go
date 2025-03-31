package database

import (
	"database/sql"
	"fmt"
	"forum/utils"
	"log"
	"os"
	"path/filepath"
	"time"

	_ "github.com/mattn/go-sqlite3"
)

// InitDB initializes the database only if it does not exist
func InitDB() (*sql.DB, error) {
	err := utils.LoadEnv(".env")
	if err != nil {
		log.Fatal(err)
	}
	dbDir := "./database"
	if err := os.MkdirAll(dbDir, 0755); err != nil {
		return nil, fmt.Errorf("failed to create database directory: %v", err)
	}

	dbPath := filepath.Join(dbDir, os.Getenv("DB_FILE"))

	// Check if the database file exists
	dbExists := true
	if _, err := os.Stat(dbPath); os.IsNotExist(err) {
		dbExists = false
	}

	// Connect to SQLite database
	db, err := sql.Open("sqlite3", dbPath+"?_foreign_keys=on")
	if err != nil {
		return nil, fmt.Errorf("failed to open database: %v", err)
	}

	// Verify connection
	if err := db.Ping(); err != nil {
		db.Close()
		return nil, fmt.Errorf("failed to connect to database: %v", err)
	}

	// Set connection pool settings
	db.SetMaxOpenConns(10)                  // Max 10 concurrent connections
	db.SetMaxIdleConns(5)                   // Keep 5 idle connections
	db.SetConnMaxLifetime(30 * time.Minute) // Refresh connections every 30 minutes

	// If the database didn't exist before, create schema and populate data
	if !dbExists {
		fmt.Println("Initializing new database...")

		if err := createTables(db); err != nil {
			db.Close()
			return nil, fmt.Errorf("failed to create tables: %v", err)
		}

		if err := createIndexes(db); err != nil {
			db.Close()
			return nil, fmt.Errorf("failed to create indexes: %v", err)
		}

		if err := populateCategories(db); err != nil {
			db.Close()
			return nil, fmt.Errorf("failed to populate categories: %v", err)
		}

		fmt.Println("Database initialized successfully.")
	} else {
		fmt.Println("Database already exists. Skipping initialization.")
	}

	return db, nil
}
