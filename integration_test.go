package main

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"

	"github.com/gin-gonic/gin"
	gowebly "github.com/gowebly/helpers"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/suite"
)

type IntegrationTestSuite struct {
	suite.Suite
	db     *pgxpool.Pool
	router *gin.Engine
}

func (suite *IntegrationTestSuite) SetupSuite() {
	// Set up the test database connection
	ctx := context.Background()
	var err error

	// Database connection string from environment variables
	dbHost := gowebly.Getenv("DB_HOST", "localhost")
	dbPort := gowebly.Getenv("DB_PORT_TEST", "5433")
	dbUser := gowebly.Getenv("DB_USER_TEST", "testuser")
	dbPassword := gowebly.Getenv("DB_PASSWORD_TEST", "testpassword")
	dbName := gowebly.Getenv("DB_NAME_TEST", "testdb")

	connStr := fmt.Sprintf("host=%s port=%s user=%s password=%s dbname=%s sslmode=disable",
		dbHost, dbPort, dbUser, dbPassword, dbName)

	// Connect to the database
	suite.db, err = pgxpool.New(ctx, connStr)
	if err != nil {
		log.Fatalf("Failed to connect to test database: %v", err)
	}

	// Set up the router
	suite.router = gin.Default()
	dbWrapper := NewPgxPoolWrapper(suite.db)
	suite.router.Use(func(c *gin.Context) {
		c.Set("db", dbWrapper)
		c.Next()
	})
	suite.router.POST("/register", RegisterUserHandler)
	suite.router.POST("/login", LoginUserHandler)

	// Set JWT key for testing
	jwtKey = []byte("test_secret")

	// Create users table
	_, err = suite.db.Exec(ctx, `
		CREATE TABLE IF NOT EXISTS users (
			id SERIAL PRIMARY KEY,
			email TEXT UNIQUE NOT NULL,
			password_hash TEXT NOT NULL,
			created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
			updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
		);
	`)
	if err != nil {
		log.Fatalf("Failed to create users table: %v", err)
	}

	_, err = suite.db.Exec(ctx, `
		CREATE TABLE IF NOT EXISTS financial_profiles (
			id SERIAL PRIMARY KEY,
			user_id INTEGER NOT NULL REFERENCES users(id),
			profile_name TEXT NOT NULL,
			full_name TEXT,
			residential_address TEXT,
			phone_number TEXT,
			employment_status TEXT,
			annual_gross_income NUMERIC,
			payroll_frequency TEXT,
			employer_name TEXT,
			employer_address TEXT,
			employer_abn TEXT,
			employer_acn TEXT,
			employer_phone_number TEXT,
			employer_email_address TEXT,
			initial_account_balance NUMERIC,
			account_bsb TEXT,
			account_number TEXT,
			account_name TEXT,
			savings_frequency TEXT,
			statement_issue_date DATE,
			statement_period_length TEXT,
			statement_start_date DATE,
			statement_end_date DATE,
			preferred_supermarket_chain TEXT,
			preferred_petrol_station_chain TEXT,
			preferred_telco_provider TEXT,
			preferred_insurance_provider TEXT,
			include_quarterly_utilities BOOLEAN,
			created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
			updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
		);
	`)
	if err != nil {
		log.Fatalf("Failed to create financial_profiles table: %v", err)
	}

	_, err = suite.db.Exec(ctx, `
		CREATE TABLE IF NOT EXISTS document_templates (
			id SERIAL PRIMARY KEY,
			user_id INTEGER NOT NULL REFERENCES users(id),
			name TEXT NOT NULL,
			html TEXT NOT NULL,
			fidelity NUMERIC NOT NULL,
			created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
			updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
		);
	`)
	if err != nil {
		log.Fatalf("Failed to create document_templates table: %v", err)
	}
}

func (suite *IntegrationTestSuite) TearDownSuite() {
	// Close the database connection
	suite.db.Close()
}

func (suite *IntegrationTestSuite) TearDownTest() {
	// Clear the users table after each test
	_, err := suite.db.Exec(context.Background(), "TRUNCATE TABLE users RESTART IDENTITY")
	if err != nil {
		log.Fatalf("Failed to truncate users table: %v", err)
	}
}

func TestIntegrationTestSuite(t *testing.T) {
	if os.Getenv("INTEGRATION") == "" {
		t.Skip("Skipping integration tests: set INTEGRATION=1 to run")
	}
	suite.Run(t, new(IntegrationTestSuite))
}

func (suite *IntegrationTestSuite) TestRegisterAndLogin() {
	// Register a new user
	registerInput := RegisterUserInput{Email: "integration@test.com", Password: "password123"}
	registerBody, _ := json.Marshal(registerInput)
	req, _ := http.NewRequest(http.MethodPost, "/register", bytes.NewBuffer(registerBody))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	suite.router.ServeHTTP(w, req)

	assert.Equal(suite.T(), http.StatusCreated, w.Code)

	// Try to log in with the new user
	loginInput := LoginUserInput{Email: "integration@test.com", Password: "password123"}
	loginBody, _ := json.Marshal(loginInput)
	req, _ = http.NewRequest(http.MethodPost, "/login", bytes.NewBuffer(loginBody))
	req.Header.Set("Content-Type", "application/json")
	w = httptest.NewRecorder()
	suite.router.ServeHTTP(w, req)

	assert.Equal(suite.T(), http.StatusOK, w.Code)
	var response map[string]string
	json.Unmarshal(w.Body.Bytes(), &response)
	assert.Contains(suite.T(), response, "token")
}
