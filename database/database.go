package database

import (
	"database/sql"
	"fmt"
	"log"
	"os"

	_ "github.com/mattn/go-sqlite3"
)

// InitDB initializes the SQLite database with the forum schema
func InitDB(dbPath string) (*sql.DB, error) {
	// Check if file exists before attempting to create it
	needsSetup := false
	_, err := os.Stat(dbPath)
	if os.IsNotExist(err) {
		needsSetup = true
	}

	// Open database connection
	db, err := sql.Open("sqlite3", dbPath)
	if err != nil {
		return nil, fmt.Errorf("error opening database: %v", err)
	}

	// Check if connection works
	if err = db.Ping(); err != nil {
		return nil, fmt.Errorf("error connecting to database: %v", err)
	}

	// Only create tables if database is new
	if needsSetup {
		if err := setupSchema(db); err != nil {
			db.Close()
			return nil, err
		}
	}

	return db, nil
}

// setupSchema creates all tables, indexes, and initial data
func setupSchema(db *sql.DB) error {
	// Enable foreign keys
	if _, err := db.Exec("PRAGMA foreign_keys = ON;"); err != nil {
		return fmt.Errorf("error enabling foreign keys: %v", err)
	}

	// Start transaction for schema creation
	tx, err := db.Begin()
	if err != nil {
		return fmt.Errorf("error starting transaction: %v", err)
	}

	// Create schema using the statements
	for _, stmt := range SchemaStatements {
		if _, err := tx.Exec(stmt); err != nil {
			tx.Rollback()
			return fmt.Errorf("error executing statement: %v\nStatement: %s", err, stmt)
		}
	}

	// Create default data
	for _, stmt := range DefaultDataStatements {
		if _, err := tx.Exec(stmt); err != nil {
			tx.Rollback()
			return fmt.Errorf("error inserting default data: %v\nStatement: %s", err, stmt)
		}
	}

	// Commit transaction
	if err := tx.Commit(); err != nil {
		return fmt.Errorf("error committing transaction: %v", err)
	}

	log.Println("Database schema created successfully")
	return nil
}
