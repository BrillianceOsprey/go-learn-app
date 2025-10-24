package handler

import (
	"net/http"

	"go-learn-app/internal/model"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

// Handler holds the database connection for all handler functions
// PURPOSE: Provide database access to all HTTP request handlers
// CREATED BY: router.NewRouter() in internal/router/router.go
// USED BY: All CRUD operation functions below
type Handler struct {
	db *gorm.DB // Database connection for performing CRUD operations
}

// NewHandler creates a new handler instance with database connection
// PURPOSE: Initialize handler with database access
// CALLED BY: router.NewRouter() in internal/router/router.go
// PARAMETERS: db - database connection from main.go
// RETURNS: *Handler - handler instance used by router
func NewHandler(db *gorm.DB) *Handler {
	return &Handler{db: db}
}

// CreateUser godoc
// @Summary Create a new user
// @Description Add a new user to the database
// @Tags users
// @Accept  json
// @Produce  json
// @Param user body model.User true "User Data"
// @Success 201 {object} model.User
// @Failure 400 {object} map[string]string
// @Failure 500 {object} map[string]string
// @Router /api/users/ [post]
//
// TRIGGERED BY: POST request to /api/users/
// REQUEST BODY: {"name": "John", "email": "john@example.com", "password": "secret"}
// WHAT IT DOES:
// 1. Receives JSON data from HTTP request
// 2. Parses JSON into User struct
// 3. Saves user to database using GORM
// 4. Returns created user as JSON (password excluded due to json:"-" tag)
func (h *Handler) CreateUser(c *gin.Context) {
	var user model.User
	// Parse JSON from request body into user struct
	if err := c.ShouldBindJSON(&user); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// Insert user into database
	if err := h.db.Create(&user).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	// Return created user with 201 status
	c.JSON(http.StatusCreated, user)
}

// GetUsers godoc
// @Summary Get all users
// @Description Retrieve all users from the database
// @Tags users
// @Produce  json
// @Success 200 {array} model.User
// @Failure 500 {object} map[string]string
// @Router /api/users/ [get]
//
// TRIGGERED BY: GET request to /api/users/
// WHAT IT DOES:
// 1. Queries database for all users
// 2. Returns array of users as JSON
func (h *Handler) GetUsers(c *gin.Context) {
	var users []model.User
	// Fetch all users from database
	if err := h.db.Find(&users).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, users)
}

// GetUser godoc
// @Summary Get a user by ID
// @Description Retrieve a single user by ID
// @Tags users
// @Produce  json
// @Param id path int true "User ID"
// @Success 200 {object} model.User
// @Failure 404 {object} map[string]string
// @Router /api/users/{id} [get]
//
// TRIGGERED BY: GET request to /api/users/123 (where 123 is user ID)
// WHAT IT DOES:
// 1. Extracts user ID from URL path
// 2. Queries database for user with that ID
// 3. Returns user as JSON or 404 if not found
func (h *Handler) GetUser(c *gin.Context) {
	// Extract ID from URL path (e.g., /api/users/123 -> "123")
	id := c.Param("id")
	var user model.User
	// Find user by ID
	if err := h.db.First(&user, id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "User not found"})
		return
	}
	c.JSON(http.StatusOK, user)
}

// UpdateUser godoc
// @Summary Update an existing user
// @Description Update user details by ID
// @Tags users
// @Accept  json
// @Produce  json
// @Param id path int true "User ID"
// @Param user body model.User true "Updated User Data"
// @Success 200 {object} model.User
// @Failure 400 {object} map[string]string
// @Failure 404 {object} map[string]string
// @Router /api/users/{id} [put]
//
// TRIGGERED BY: PUT request to /api/users/123 with JSON body
// REQUEST BODY: {"name": "Jane", "email": "jane@example.com"}
// WHAT IT DOES:
// 1. Extracts user ID from URL
// 2. Checks if user exists in database
// 3. Parses new data from JSON request body
// 4. Updates user record in database
// 5. Returns updated user as JSON
func (h *Handler) UpdateUser(c *gin.Context) {
	// Extract ID from URL
	id := c.Param("id")
	var user model.User
	// Check if user exists
	if err := h.db.First(&user, id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "User not found"})
		return
	}

	// Parse updated data from request body
	var input model.User
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// Update user in database
	h.db.Model(&user).Updates(input)
	c.JSON(http.StatusOK, user)
}

// DeleteUser godoc
// @Summary Delete a user
// @Description Remove a user by ID
// @Tags users
// @Produce  json
// @Param id path int true "User ID"
// @Success 200 {object} map[string]string
// @Failure 500 {object} map[string]string
// @Router /api/users/{id} [delete]
//
// TRIGGERED BY: DELETE request to /api/users/123
// WHAT IT DOES:
// 1. Extracts user ID from URL
// 2. Soft deletes user from database (sets deleted_at timestamp)
// 3. Returns success message
// NOTE: GORM uses soft delete by default - record stays in database but is hidden
func (h *Handler) DeleteUser(c *gin.Context) {
	// Extract ID from URL
	id := c.Param("id")
	// Soft delete user (sets deleted_at field)
	if err := h.db.Delete(&model.User{}, id).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "User deleted"})
}
