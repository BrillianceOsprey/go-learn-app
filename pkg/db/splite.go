package db

import (
	"fmt"
	"go-learn-app/internal/model"

	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
)

// NewSQLiteDB initializes and returns a SQLite database connection
// PURPOSE: Set up database connection and ensure tables exist
// CALLED BY: main.go during application startup
// PARAMETERS: dsn (Data Source Name) - the database file path
// RETURNS: *gorm.DB - database connection object used by handlers
//
// WHAT IT DOES:
// 1. Opens connection to SQLite database file
// 2. Auto-migrates User model (creates/updates 'users' table with columns)
// 3. Returns database connection for use by handlers
func NewSQLiteDB(dsn string) *gorm.DB {
	// Open SQLite database connection
	db, err := gorm.Open(sqlite.Open(dsn), &gorm.Config{})
	if err != nil {
		fmt.Println("DB connection error:", err)
		return nil
	}

	// Auto migrate models - creates or updates database tables
	// This looks at internal/model/user.go and creates a 'users' table
	// with columns: id, created_at, updated_at, deleted_at, name, email, password
	if err := db.AutoMigrate(&model.User{}); err != nil {
		fmt.Println("Migration error:", err)
		return nil
	}
	return db
}
