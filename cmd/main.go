// @title Go Learn App API
// @version 1.0
// @description This is a simple CRUD API for users built with Gin and GORM
// @host localhost:8080
// @BasePath /
package main

import (
	"fmt"
	"go-learn-app/internal/config"
	"go-learn-app/internal/router"
	"go-learn-app/pkg/db"
	"log"
)

// main is the ENTRY POINT of the application - THIS IS WHERE THE PROJECT STARTS
// Execution Flow:
// 1. main() -> 2. config -> 3. database -> 4. router -> 5. handlers -> 6. server starts
func main() {
	fmt.Println("Starting server...")

	// STEP 1: Get database configuration
	// Calls config.GetDBPath() from internal/config/config.go
	// Returns the path where SQLite database file will be stored
	dsn := config.GetDBPath()

	// STEP 2: Initialize database connection
	// Calls db.NewSQLiteDB() from pkg/db/splite.go
	// This function:
	// - Opens SQLite database connection
	// - Auto-migrates the User model (creates/updates tables)
	// - Returns *gorm.DB instance for database operations
	gormDB := db.NewSQLiteDB(dsn)
	if gormDB == nil {
		log.Fatal("Failed to initialize database")
	}

	// STEP 3: Setup HTTP router and routes
	// Calls router.NewRouter() from internal/router/router.go
	// This function:
	// - Creates Gin web framework instance
	// - Initializes handlers (which need the database)
	// - Registers all API endpoints (/api/users/...)
	// - Sets up Swagger documentation endpoint
	// - Returns configured *gin.Engine
	r := router.NewRouter(gormDB)

	// STEP 4: Start the HTTP server
	// Listens on port 8080 and handles incoming HTTP requests
	fmt.Printf("Server starting on http://localhost:8080\n")
	if err := r.Run(":8080"); err != nil {
		log.Fatal(err)
	}
}
