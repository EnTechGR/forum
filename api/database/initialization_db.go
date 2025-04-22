package database

import (
	"database/sql"
	"fmt"
	"os"
	"path/filepath"

	"platform.zone01.gr/git/ychaniot/forum/config"

	_ "github.com/mattn/go-sqlite3"
)

// InitDB initializes the database only if it does not exist
func InitDB() (*sql.DB, error) {
	dbPath := config.Config.DBPath
	dbDir := filepath.Dir(dbPath)

	if err := os.MkdirAll(dbDir, 0755); err != nil {
		return nil, fmt.Errorf("failed to create database directory: %v", err)
	}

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
	db.SetMaxOpenConns(config.Config.DBMaxConnections)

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
