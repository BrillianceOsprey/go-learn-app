package config

// GetDBPath returns the database file path
// PURPOSE: Centralized configuration for database location
// CALLED BY: main.go during application startup
// RETURNS: String path where SQLite database file will be created/accessed
func GetDBPath() string {
	return "./database.db"
}
