package main

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

// MockDB is a mock for the DB interface
type MockDB struct {
	mock.Mock
}

func (m *MockDB) QueryRow(ctx context.Context, sql string, args ...interface{}) pgx.Row {
	allArgs := append([]interface{}{ctx, sql}, args...)
	callArgs := m.Called(allArgs...)
	return callArgs.Get(0).(pgx.Row)
}

// MockRow is a mock for pgx.Row
type MockRow struct {
	mock.Mock
}

func (m *MockRow) Scan(dest ...interface{}) error {
	args := m.Called(dest...)
	return args.Error(0)
}

func setupRouterWithDb(db DB) *gin.Engine {
	r := gin.Default()
	r.Use(func(c *gin.Context) {
		c.Set("db", db)
		c.Next()
	})
	return r
}

func TestRegisterUserHandler(t *testing.T) {
	gin.SetMode(gin.TestMode)
	jwtKey = []byte("test_secret")

	t.Run("Successful Registration", func(t *testing.T) {
		mockDb := new(MockDB)
		mockRow := new(MockRow)
		router := setupRouterWithDb(mockDb)
		router.POST("/register", RegisterUserHandler)

		userInput := RegisterUserInput{Email: "test@example.com", Password: "password123"}
		userResponse := UserResponse{ID: 1, Email: "test@example.com", CreatedAt: time.Now(), UpdatedAt: time.Now()}

		mockRow.On("Scan", mock.Anything, mock.Anything, mock.Anything, mock.Anything).Run(func(args mock.Arguments) {
			*(args.Get(0).(*int)) = userResponse.ID
			*(args.Get(1).(*string)) = userResponse.Email
			*(args.Get(2).(*time.Time)) = userResponse.CreatedAt
			*(args.Get(3).(*time.Time)) = userResponse.UpdatedAt
		}).Return(nil)
		mockDb.On("QueryRow", mock.Anything, mock.Anything, mock.Anything).Return(mockRow)

		body, _ := json.Marshal(userInput)
		req, _ := http.NewRequest(http.MethodPost, "/register", bytes.NewBuffer(body))
		req.Header.Set("Content-Type", "application/json")
		w := httptest.NewRecorder()
		router.ServeHTTP(w, req)

		assert.Equal(t, http.StatusCreated, w.Code)
		var createdUser UserResponse
		json.Unmarshal(w.Body.Bytes(), &createdUser)
		assert.Equal(t, userInput.Email, createdUser.Email)
	})

	t.Run("User Already Exists", func(t *testing.T) {
		mockDb := new(MockDB)
		mockRow := new(MockRow)
		router := setupRouterWithDb(mockDb)
		router.POST("/register", RegisterUserHandler)

		userInput := RegisterUserInput{Email: "test@example.com", Password: "password123"}

		mockRow.On("Scan", mock.Anything, mock.Anything, mock.Anything, mock.Anything).Return(errors.New("user already exists"))
		mockDb.On("QueryRow", mock.Anything, mock.Anything, mock.Anything).Return(mockRow)

		body, _ := json.Marshal(userInput)
		req, _ := http.NewRequest(http.MethodPost, "/register", bytes.NewBuffer(body))
		req.Header.Set("Content-Type", "application/json")
		w := httptest.NewRecorder()
		router.ServeHTTP(w, req)

		assert.Equal(t, http.StatusInternalServerError, w.Code)
		assert.Contains(t, w.Body.String(), "Failed to create. User already exists")
	})

	t.Run("Invalid Input", func(t *testing.T) {
		mockDb := new(MockDB)
		router := setupRouterWithDb(mockDb)
		router.POST("/register", RegisterUserHandler)

		userInput := map[string]string{"email": "not-an-email", "password": "123"}
		body, _ := json.Marshal(userInput)
		req, _ := http.NewRequest(http.MethodPost, "/register", bytes.NewBuffer(body))
		req.Header.Set("Content-Type", "application/json")
		w := httptest.NewRecorder()
		router.ServeHTTP(w, req)

		assert.Equal(t, http.StatusBadRequest, w.Code)
	})
}

func TestLoginUserHandler(t *testing.T) {
	gin.SetMode(gin.TestMode)
	jwtKey = []byte("test_secret")

	t.Run("Successful Login", func(t *testing.T) {
		mockDb := new(MockDB)
		mockRow := new(MockRow)
		router := setupRouterWithDb(mockDb)
		router.POST("/login", LoginUserHandler)

		loginInput := LoginUserInput{Email: "test@example.com", Password: "password123"}
		params := &argon2Params{memory: 64 * 1024, iterations: 3, parallelism: 2, saltLength: 16, keyLength: 32}
		hashedPassword, _ := hashPassword(loginInput.Password, params)
		storedUser := User{ID: 1, Email: loginInput.Email, PasswordHash: hashedPassword}

		mockRow.On("Scan", mock.Anything, mock.Anything, mock.Anything).Run(func(args mock.Arguments) {
			*(args.Get(0).(*int)) = storedUser.ID
			*(args.Get(1).(*string)) = storedUser.Email
			*(args.Get(2).(*string)) = storedUser.PasswordHash
		}).Return(nil)
		mockDb.On("QueryRow", mock.Anything, mock.Anything, mock.Anything).Return(mockRow)

		body, _ := json.Marshal(loginInput)
		req, _ := http.NewRequest(http.MethodPost, "/login", bytes.NewBuffer(body))
		req.Header.Set("Content-Type", "application/json")
		w := httptest.NewRecorder()
		router.ServeHTTP(w, req)

		assert.Equal(t, http.StatusOK, w.Code)
		var response map[string]string
		json.Unmarshal(w.Body.Bytes(), &response)
		assert.Contains(t, response, "token")
	})

	t.Run("Invalid Credentials - User Not Found", func(t *testing.T) {
		mockDb := new(MockDB)
		mockRow := new(MockRow)
		router := setupRouterWithDb(mockDb)
		router.POST("/login", LoginUserHandler)

		loginInput := LoginUserInput{Email: "nouser@example.com", Password: "password123"}

		mockRow.On("Scan", mock.Anything, mock.Anything, mock.Anything).Return(pgx.ErrNoRows)
		mockDb.On("QueryRow", mock.Anything, mock.Anything, mock.Anything).Return(mockRow)

		body, _ := json.Marshal(loginInput)
		req, _ := http.NewRequest(http.MethodPost, "/login", bytes.NewBuffer(body))
		req.Header.Set("Content-Type", "application/json")
		w := httptest.NewRecorder()
		router.ServeHTTP(w, req)

		assert.Equal(t, http.StatusUnauthorized, w.Code)
		assert.Contains(t, w.Body.String(), "Invalid email or password")
	})

}
