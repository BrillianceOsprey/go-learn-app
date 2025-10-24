package router

import (
	"go-learn-app/internal/handler"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"

	_ "go-learn-app/docs"

	swaggerFiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"
)

// NewRouter sets up all HTTP routes and returns the router
// PURPOSE: Configure all API endpoints and connect them to handler functions
// CALLED BY: main.go after database is initialized
// PARAMETERS: db - database connection to pass to handlers
// RETURNS: *gin.Engine - configured HTTP router
//
// WHAT IT DOES:
// 1. Creates Gin router (HTTP framework)
// 2. Creates handler instance (passes database to it)
// 3. Registers all API endpoints (maps URLs to handler functions)
// 4. Sets up Swagger documentation
func NewRouter(db *gorm.DB) *gin.Engine {
	// Create Gin router with default middleware (logger, recovery)
	r := gin.Default()

	// Create handler instance - passes database connection to handlers
	// This allows handlers to perform database operations
	h := handler.NewHandler(db)

	// Swagger documentation endpoint
	// Access at: http://localhost:8080/swagger/index.html
	r.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerFiles.Handler))

	// Group all user-related endpoints under /api/users
	// This creates a RESTful API with these endpoints:
	users := r.Group("/api/users")
	{
		users.POST("/", h.CreateUser)      // POST   /api/users/     - Create new user
		users.GET("/", h.GetUsers)         // GET    /api/users/     - Get all users
		users.GET("/:id", h.GetUser)       // GET    /api/users/123  - Get user by ID
		users.PUT("/:id", h.UpdateUser)    // PUT    /api/users/123  - Update user by ID
		users.DELETE("/:id", h.DeleteUser) // DELETE /api/users/123  - Delete user by ID
	}

	return r
}
