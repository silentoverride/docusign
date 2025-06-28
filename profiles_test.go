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
	"time"

	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/stretchr/testify/assert"
)

// --- Test Suite ---
var (
	testDB *pgxpool.Pool
	router *gin.Engine
)

func TestMain(m *testing.M) {
	gin.SetMode(gin.TestMode)

	var err error
	// IMPORTANT: Replace with your actual test database connection string
	dbUser := os.Getenv("DB_USER")
	dbPassword := os.Getenv("DB_PASSWORD")
	dbHost := os.Getenv("DB_HOST")
	dbPort := os.Getenv("DB_PORT")
	dbName := os.Getenv("DB_NAME")
	databaseUrl := fmt.Sprintf("postgres://%s:%s@%s:%s/%s?sslmode=disable", dbUser, dbPassword, dbHost, dbPort, dbName)

	testDB, err = pgxpool.New(context.Background(), databaseUrl)
	if err != nil {
		log.Fatalf("Unable to connect to test database: %v\n", err)
	}
	defer testDB.Close()

	router = gin.Default()
	router.Use(func(c *gin.Context) {
		c.Set("db", testDB)
		c.Next()
	})

	router.Use(func(c *gin.Context) {
		userIDStr := c.GetHeader("X-User-ID")
		if userIDStr != "" {
			var userID int
			fmt.Sscanf(userIDStr, "%d", &userID)
			c.Set("userID", userID)
		}
		c.Next()
	})

	router.POST("/api/profiles", CreateProfileHandler)
	router.GET("/api/profiles", GetProfilesHandler)
	router.GET("/api/profiles/:id", GetProfileHandler)
	router.PUT("/api/profiles/:id", UpdateProfileHandler)
	router.DELETE("/api/profiles/:id", DeleteProfileHandler)

	// Clean up before running tests
	_, _ = testDB.Exec(context.Background(), "TRUNCATE TABLE financial_profiles, users RESTART IDENTITY CASCADE")

	exitCode := m.Run()

	// Clean up after tests
	_, _ = testDB.Exec(context.Background(), "TRUNCATE TABLE financial_profiles, users RESTART IDENTITY CASCADE")

	os.Exit(exitCode)
}

func createTestUser(email, password string) (int, error) {
	var userID int
	hashedPassword, _ := hashPassword(password, &argon2Params{
		memory:      64 * 1024,
		iterations:  3,
		parallelism: 2,
		saltLength:  16,
		keyLength:   32,
	})
	err := testDB.QueryRow(context.Background(), "INSERT INTO users (email, password_hash) VALUES ($1, $2) RETURNING id", email, hashedPassword).Scan(&userID)
	return userID, err
}

func createTestProfile(userID int, profileName string) (int, error) {
	var profileID int
	err := testDB.QueryRow(context.Background(),
		`INSERT INTO financial_profiles (user_id, profile_name, full_name, residential_address, phone_number, employment_status, annual_gross_income, payroll_frequency, employer_name, employer_address, employer_abn, initial_account_balance, account_bsb, account_number, account_name, statement_issue_date, statement_period_length)
		VALUES ($1, $2, 'Test User', '123 Test St', '0412345678', 'Full-time', 80000, 'Monthly', 'Test Corp', '456 Business Rd', '12345678901', 5000, '062-000', '12345678', 'Test Account', '2025-01-01', '3 Months') RETURNING id`,
		userID, profileName).Scan(&profileID)
	return profileID, err
}

func TestCreateProfileHandler(t *testing.T) {
	_, _ = testDB.Exec(context.Background(), "TRUNCATE TABLE financial_profiles, users RESTART IDENTITY CASCADE")
	userID, _ := createTestUser("test@example.com", "$DB_TEST_PASSWORD")

	newProfile := FinancialProfile{
		ProfileName:                 "Test Profile",
		FullName:                    "Test User",
		ResidentialAddress:          "123 Test St, Sydney NSW 2000",
		PhoneNumber:                 "0412345678",
		EmploymentStatus:            "Full-time",
		AnnualGrossIncome:           95000.00,
		PayrollFrequency:            "Fortnightly",
		EmployerName:                "ACME Corp",
		EmployerAddress:             "456 Business Rd, Sydney NSW 2000",
		EmployerABN:                 "12345678901",
		EmployerACN:                 "123456789",
		EmployerPhoneNumber:         "0298765432",
		EmployerEmailAddress:        "hr@acmecorp.com",
		InitialAccountBalance:       5250.75,
		AccountBSB:                  "062-000",
		AccountNumber:               "12345678",
		AccountName:                 "Test User Everyday",
		SavingsFrequency:            "Fortnightly",
		StatementIssueDate:          time.Date(2025, 7, 15, 0, 0, 0, 0, time.UTC),
		StatementPeriodLength:       "3 Months",
		StatementStartDate:          time.Date(2025, 4, 15, 0, 0, 0, 0, time.UTC),
		StatementEndDate:            time.Date(2025, 7, 15, 0, 0, 0, 0, time.UTC),
		PreferredSupermarketChain:   "Woolworths",
		PreferredPetrolStationChain: "Shell",
		PreferredTelcoProvider:      "Telstra",
		PreferredInsuranceProvider:  "AAMI",
		IncludeQuarterlyUtilities:   true,
	}
	body, _ := json.Marshal(newProfile)

	req, _ := http.NewRequest(http.MethodPost, "/api/profiles", bytes.NewBuffer(body))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-User-ID", fmt.Sprintf("%d", userID))

	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusCreated, w.Code)

	var createdProfile FinancialProfile
	json.Unmarshal(w.Body.Bytes(), &createdProfile)

	assert.Equal(t, newProfile.ProfileName, createdProfile.ProfileName)
	assert.Equal(t, newProfile.FullName, createdProfile.FullName)
	assert.NotZero(t, createdProfile.ID)
	assert.Equal(t, userID, createdProfile.UserID)
}

func TestGetProfilesHandler(t *testing.T) {
	_, _ = testDB.Exec(context.Background(), "TRUNCATE TABLE financial_profiles, users RESTART IDENTITY CASCADE")
	userID, _ := createTestUser("test@example.com", "password")
	_, _ = createTestProfile(userID, "Profile 1")
	_, _ = createTestProfile(userID, "Profile 2")

	req, _ := http.NewRequest(http.MethodGet, "/api/profiles", nil)
	req.Header.Set("X-User-ID", fmt.Sprintf("%d", userID))

	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)

	var profiles []map[string]interface{}
	json.Unmarshal(w.Body.Bytes(), &profiles)

	assert.Len(t, profiles, 2)
	assert.Equal(t, "Profile 2", profiles[0]["profile_name"]) // Ordered by updated_at desc
	assert.Equal(t, "Profile 1", profiles[1]["profile_name"])
}

func TestGetProfileHandler(t *testing.T) {
	_, _ = testDB.Exec(context.Background(), "TRUNCATE TABLE financial_profiles, users RESTART IDENTITY CASCADE")
	user1ID, _ := createTestUser("user1@example.com", "password")
	user2ID, _ := createTestUser("user2@example.com", "password")
	profile1ID, _ := createTestProfile(user1ID, "User 1 Profile")

	t.Run("Success", func(t *testing.T) {
		req, _ := http.NewRequest(http.MethodGet, fmt.Sprintf("/api/profiles/%d", profile1ID), nil)
		req.Header.Set("X-User-ID", fmt.Sprintf("%d", user1ID))

		w := httptest.NewRecorder()
		router.ServeHTTP(w, req)

		assert.Equal(t, http.StatusOK, w.Code)
		var profile FinancialProfile
		json.Unmarshal(w.Body.Bytes(), &profile)
		assert.Equal(t, "User 1 Profile", profile.ProfileName)
	})

	t.Run("Not Found", func(t *testing.T) {
		req, _ := http.NewRequest(http.MethodGet, "/api/profiles/999", nil)
		req.Header.Set("X-User-ID", fmt.Sprintf("%d", user1ID))

		w := httptest.NewRecorder()
		router.ServeHTTP(w, req)

		assert.Equal(t, http.StatusNotFound, w.Code)
	})

	t.Run("Forbidden", func(t *testing.T) {
		req, _ := http.NewRequest(http.MethodGet, fmt.Sprintf("/api/profiles/%d", profile1ID), nil)
		req.Header.Set("X-User-ID", fmt.Sprintf("%d", user2ID))

		w := httptest.NewRecorder()
		router.ServeHTTP(w, req)

		assert.Equal(t, http.StatusNotFound, w.Code)
	})
}

func TestUpdateProfileHandler(t *testing.T) {
	_, _ = testDB.Exec(context.Background(), "TRUNCATE TABLE financial_profiles, users RESTART IDENTITY CASCADE")
	userID, _ := createTestUser("test@example.com", "password")
	profileID, _ := createTestProfile(userID, "Original Name")

	updatedProfile := FinancialProfile{
		ProfileName:           "Updated Name",
		FullName:              "Updated User",
		ResidentialAddress:    "456 Updated St",
		PhoneNumber:           "0498765432",
		EmploymentStatus:      "Part-time",
		AnnualGrossIncome:     60000.00,
		PayrollFrequency:      "Weekly",
		EmployerName:          "New Corp",
		EmployerAddress:       "789 New Rd",
		EmployerABN:           "98765432109",
		InitialAccountBalance: 10000,
		AccountBSB:            "082-000",
		AccountNumber:         "87654321",
		AccountName:           "Updated Account",
		StatementIssueDate:    time.Now(),
		StatementPeriodLength: "1 Month",
	}
	body, _ := json.Marshal(updatedProfile)

	req, _ := http.NewRequest(http.MethodPut, fmt.Sprintf("/api/profiles/%d", profileID), bytes.NewBuffer(body))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-User-ID", fmt.Sprintf("%d", userID))

	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)

	var updatedName string
	err := testDB.QueryRow(context.Background(), "SELECT profile_name FROM financial_profiles WHERE id = $1", profileID).Scan(&updatedName)
	assert.NoError(t, err)
	assert.Equal(t, "Updated Name", updatedName)
}

func TestDeleteProfileHandler(t *testing.T) {
	_, _ = testDB.Exec(context.Background(), "TRUNCATE TABLE financial_profiles, users RESTART IDENTITY CASCADE")
	user1ID, _ := createTestUser("user1@example.com", "password")
	user2ID, _ := createTestUser("user2@example.com", "password")
	profile1ID, _ := createTestProfile(user1ID, "To Be Deleted")

	t.Run("Forbidden", func(t *testing.T) {
		req, _ := http.NewRequest(http.MethodDelete, fmt.Sprintf("/api/profiles/%d", profile1ID), nil)
		req.Header.Set("X-User-ID", fmt.Sprintf("%d", user2ID))

		w := httptest.NewRecorder()
		router.ServeHTTP(w, req)

		assert.Equal(t, http.StatusNotFound, w.Code)
	})

	t.Run("Success", func(t *testing.T) {
		req, _ := http.NewRequest(http.MethodDelete, fmt.Sprintf("/api/profiles/%d", profile1ID), nil)
		req.Header.Set("X-User-ID", fmt.Sprintf("%d", user1ID))

		w := httptest.NewRecorder()
		router.ServeHTTP(w, req)

		assert.Equal(t, http.StatusNoContent, w.Code)

		var count int
		err := testDB.QueryRow(context.Background(), "SELECT COUNT(*) FROM financial_profiles WHERE id = $1", profile1ID).Scan(&count)
		assert.NoError(t, err)
		assert.Equal(t, 0, count)
	})

	t.Run("Not Found", func(t *testing.T) {
		req, _ := http.NewRequest(http.MethodDelete, "/api/profiles/999", nil)
		req.Header.Set("X-User-ID", fmt.Sprintf("%d", user1ID))

		w := httptest.NewRecorder()
		router.ServeHTTP(w, req)

		assert.Equal(t, http.StatusNotFound, w.Code)
	})
}
