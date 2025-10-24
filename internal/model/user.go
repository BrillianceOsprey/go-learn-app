package model

import "gorm.io/gorm"

// User represents a user in the database
// PURPOSE: Define the data structure for user records
// USED BY:
// - pkg/db/splite.go for auto-migration (creating database tables)
// - internal/handler/handler.go for CRUD operations
//
// RELATIONSHIP TO DATABASE:
// This struct maps to a 'users' table in SQLite with these columns:
// - id (from gorm.Model)
// - created_at (from gorm.Model)
// - updated_at (from gorm.Model)
// - deleted_at (from gorm.Model) - for soft deletes
// - name
// - email
// - password
type User struct {
	gorm.Model        // Adds: ID, CreatedAt, UpdatedAt, DeletedAt fields
	Name       string `json:"name"`
	Email      string `json:"email"`
	Password   string `json:"-"` // "-" means this field won't be shown in JSON responses (security)
}
