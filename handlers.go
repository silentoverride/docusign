package main

import (
	"log/slog"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5"
	"github.com/silentoverride/docusign/templates/pages"
)

// ProfileHandler handles the user profile endpoint.
func ProfileHandler(c *gin.Context) {
	userID, exists := c.Get("userID")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "User not authenticated"})
		return
	}

	db, ok := c.MustGet("db").(DB)
	if !ok {
		c.JSON(http.StatusInternalServerError, gin.H{"status": "error", "message": "database connection not available"})
		return
	}

	var user User
	err := db.QueryRow(c.Request.Context(), "SELECT id, email, created_at, updated_at FROM users WHERE id = $1", userID).Scan(&user.ID, &user.Email, &user.CreatedAt, &user.UpdatedAt)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to retrieve user profile"})
		return
	}

	c.JSON(http.StatusOK, user)
}

// RegisterUserHandler handles the user registration endpoint.
func RegisterUserHandler(c *gin.Context) {
	var userInput RegisterUserInput
	if err := c.ShouldBindJSON(&userInput); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid input"})
		return
	}

	params := &argon2Params{
		memory:      128 * 1024,
		iterations:  4,
		parallelism: 2,
		saltLength:  16,
		keyLength:   32,
	}

	hashedPassword, err := hashPassword(userInput.Password, params)
	if err != nil {
		slog.Error("Failed to hash password", "details", err.Error())
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to process password"})
		return
	}

	db, ok := c.MustGet("db").(DB)
	if !ok {
		c.JSON(http.StatusInternalServerError, gin.H{"status": "error", "message": "database connection not available"})
		return
	}

	var createdUser UserResponse
	err = db.QueryRow(c.Request.Context(), "INSERT INTO users (email, password_hash) VALUES ($1, $2) RETURNING id, email, created_at, updated_at", userInput.Email, hashedPassword).Scan(&createdUser.ID, &createdUser.Email, &createdUser.CreatedAt, &createdUser.UpdatedAt)
	if err != nil {
		slog.Error("Failed to create user", "details", err.Error())
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to create. User already exists"})
		return
	}

	c.JSON(http.StatusCreated, createdUser)
}

// LoginUserHandler handles the user login endpoint.
func LoginUserHandler(c *gin.Context) {
	var loginDetails LoginUserInput
	if err := c.ShouldBindJSON(&loginDetails); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid input"})
		return
	}

	db, ok := c.MustGet("db").(DB)
	if !ok {
		c.JSON(http.StatusInternalServerError, gin.H{"status": "error", "message": "database connection not available"})
		return
	}

	var storedUser User
	err := db.QueryRow(c.Request.Context(), "SELECT id, email, password_hash FROM users WHERE email = $1", loginDetails.Email).Scan(&storedUser.ID, &storedUser.Email, &storedUser.PasswordHash)
	if err != nil {
		if err == pgx.ErrNoRows {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "Invalid email or password"})
		} else {
			slog.Error("Failed to retrieve user", "details", err.Error())
			c.JSON(http.StatusInternalServerError, gin.H{"error": "An error occurred during login"})
		}
		return
	}

	match, err := verifyPassword(loginDetails.Password, storedUser.PasswordHash)
	if err != nil {
		slog.Error("Failed to verify password", "details", err.Error())
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to verify password"})
		return
	}

	if !match {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Invalid email or password"})
		return
	}

	tokenString, err := generateJWT(storedUser.ID)
	if err != nil {
		slog.Error("Failed to generate token", "details", err.Error())
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to generate token"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"token": tokenString})
}

// IndexViewHandler handles the index page view.
func IndexViewHandler(c *gin.Context) {
	c.HTML(http.StatusOK, "index", pages.BodyContent("Welcome", "This is the index page."))
}

// ShowContentAPIHandler handles the API endpoint for showing content.
func ShowContentAPIHandler(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{
		"message": "Hello, World!",
	})
}

// HealthCheckAPIHandler handles the API endpoint for health checks.
func HealthCheckAPIHandler(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{
		"status": "ok",
	})
}
