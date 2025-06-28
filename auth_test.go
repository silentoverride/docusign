package main

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestHashAndPasswordVerification(t *testing.T) {
	params := &argon2Params{
		memory:      128 * 1024,
		iterations:  4,
		parallelism: 2,
		saltLength:  16,
		keyLength:   32,
	}
	password := "password123"

	hash, err := hashPassword(password, params)
	require.NoError(t, err, "Failed to hash password")
	require.NotEmpty(t, hash, "Hash should not be empty")

	match, err := verifyPassword(password, hash)
	require.NoError(t, err, "Password verification failed")
	assert.True(t, match, "Password should match")

	wrongPassword := "wrongpassword"
	match, err = verifyPassword(wrongPassword, hash)
	require.NoError(t, err, "Password verification with wrong password failed")
	assert.False(t, match, "Wrong password should not match")
}

func TestGenerateJWT(t *testing.T) {
	jwtKey = []byte("$JEW_TEST_SECRET") // Use a fixed key for testing
	userID := 123

	tokenString, err := generateJWT(userID)
	require.NoError(t, err, "Failed to generate JWT")
	require.NotEmpty(t, tokenString, "JWT string should not be empty")

	claims := &Claims{}
	token, err := jwt.ParseWithClaims(tokenString, claims, func(token *jwt.Token) (interface{}, error) {
		return jwtKey, nil
	})

	require.NoError(t, err, "Failed to parse JWT")
	require.True(t, token.Valid, "Token should be valid")
	assert.Equal(t, userID, claims.UserID, "UserID in claims should match")
	assert.WithinDuration(t, time.Now().Add(24*time.Hour), claims.ExpiresAt.Time, 5*time.Second, "Expiration time should be approximately 24 hours from now")
}

func TestAuthMiddleware(t *testing.T) {
	jwtKey = []byte("$JWT_TEST_SECRET")
	gin.SetMode(gin.TestMode)

	// Helper function to create a test router with the middleware
	setupRouter := func() *gin.Engine {
		r := gin.New()
		r.Use(authMiddleware())
		r.GET("/test", func(c *gin.Context) {
			userID, exists := c.Get("userID")
			if !exists {
				c.JSON(http.StatusInternalServerError, gin.H{"error": "userID not found in context"})
				return
			}
			c.JSON(http.StatusOK, gin.H{"userID": userID})
		})
		return r
	}

	t.Run("Valid Token", func(t *testing.T) {
		r := setupRouter()
		token, _ := generateJWT(123)
		req, _ := http.NewRequest(http.MethodGet, "/test", nil)
		req.Header.Set("Authorization", "Bearer "+token)
		w := httptest.NewRecorder()
		r.ServeHTTP(w, req)

		assert.Equal(t, http.StatusOK, w.Code)
		assert.JSONEq(t, `{"userID":123}`, w.Body.String())
	})

	t.Run("Missing Token", func(t *testing.T) {
		r := setupRouter()
		req, _ := http.NewRequest(http.MethodGet, "/test", nil)
		w := httptest.NewRecorder()
		r.ServeHTTP(w, req)

		assert.Equal(t, http.StatusUnauthorized, w.Code)
		assert.Contains(t, w.Body.String(), "Authorization token is missing or malformed")
	})

	t.Run("Invalid Token", func(t *testing.T) {
		r := setupRouter()
		req, _ := http.NewRequest(http.MethodGet, "/test", nil)
		req.Header.Set("Authorization", "Bearer invalidtoken")
		w := httptest.NewRecorder()
		r.ServeHTTP(w, req)

		assert.Equal(t, http.StatusUnauthorized, w.Code)
		assert.Contains(t, w.Body.String(), "Invalid or expired token")
	})

	t.Run("Malformed Token", func(t *testing.T) {
		r := setupRouter()
		req, _ := http.NewRequest(http.MethodGet, "/test", nil)
		req.Header.Set("Authorization", "invalidformat")
		w := httptest.NewRecorder()
		r.ServeHTTP(w, req)

		assert.Equal(t, http.StatusUnauthorized, w.Code)
		assert.Contains(t, w.Body.String(), "Authorization token is missing or malformed")
	})
}
