package main

import (
	"log/slog"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/silentoverride/docusign/templates/pages"
)

// ProfilesViewHandler renders the profiles page, displaying a list of financial profiles.
func ProfilesViewHandler(c *gin.Context) {
	db, ok := c.MustGet("db").(*pgxpool.Pool)
	if !ok {
		slog.Error("database connection not available")
		c.HTML(http.StatusInternalServerError, "error", gin.H{"message": "database connection not available"})
		return
	}

	rows, err := db.Query(c.Request.Context(), "SELECT id, profile_name, updated_at FROM financial_profiles ORDER BY updated_at DESC")
	if err != nil {
		slog.Error("failed to retrieve profiles", "details", err)
		c.HTML(http.StatusInternalServerError, "error", gin.H{"message": "Failed to retrieve profiles"})
		return
	}
	defer rows.Close()

	var profiles []pages.FinancialProfile
	for rows.Next() {
		var p pages.FinancialProfile
		if err := rows.Scan(&p.ID, &p.ProfileName, &p.UpdatedAt); err != nil {
			slog.Error("failed to scan profile", "details", err)
			c.HTML(http.StatusInternalServerError, "error", gin.H{"message": "Failed to process profiles"})
			return
		}
		profiles = append(profiles, p)
	}

	if err = rows.Err(); err != nil {
		slog.Error("error iterating over profiles", "details", err)
		c.HTML(http.StatusInternalServerError, "error", gin.H{"message": "Failed to retrieve profiles"})
		return
	}

	c.HTML(http.StatusOK, "", pages.Profiles(profiles))
}

// CreateProfileHandler handles the creation of a new financial profile.
func CreateProfileHandler(c *gin.Context) {
	var newProfile FinancialProfile
	if err := c.ShouldBindJSON(&newProfile); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid input"})
		return
	}

	userID, exists := c.Get("userID")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "User not authenticated"})
		return
	}
	newProfile.UserID = userID.(int)

	db, ok := c.MustGet("db").(*pgxpool.Pool)
	if !ok {
		c.JSON(http.StatusInternalServerError, gin.H{"status": "error", "message": "database connection not available"})
		return
	}

	err := db.QueryRow(c.Request.Context(),
		`INSERT INTO financial_profiles (
			user_id, profile_name, full_name, residential_address, phone_number,
			employment_status, annual_gross_income, payroll_frequency, employer_name,
			employer_address, employer_abn, employer_acn, employer_phone_number,
			employer_email_address, initial_account_balance, account_bsb,
			account_number, account_name, savings_frequency, statement_issue_date,
			statement_period_length, statement_start_date, statement_end_date,
			preferred_supermarket_chain, preferred_petrol_station_chain,
			preferred_telco_provider, preferred_insurance_provider,
			include_quarterly_utilities
		) VALUES (
			$1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14, $15, $16,
			$17, $18, $19, $20, $21, $22, $23, $24, $25, $26, $27, $28
		) RETURNING id, created_at, updated_at`,
		newProfile.UserID, newProfile.ProfileName, newProfile.FullName, newProfile.ResidentialAddress, newProfile.PhoneNumber,
		newProfile.EmploymentStatus, newProfile.AnnualGrossIncome, newProfile.PayrollFrequency, newProfile.EmployerName,
		newProfile.EmployerAddress, newProfile.EmployerABN, newProfile.EmployerACN, newProfile.EmployerPhoneNumber,
		newProfile.EmployerEmailAddress, newProfile.InitialAccountBalance, newProfile.AccountBSB,
		newProfile.AccountNumber, newProfile.AccountName, newProfile.SavingsFrequency, newProfile.StatementIssueDate,
		newProfile.StatementPeriodLength, newProfile.StatementStartDate, newProfile.StatementEndDate,
		newProfile.PreferredSupermarketChain, newProfile.PreferredPetrolStationChain,
		newProfile.PreferredTelcoProvider, newProfile.PreferredInsuranceProvider,
		newProfile.IncludeQuarterlyUtilities,
	).Scan(&newProfile.ID, &newProfile.CreatedAt, &newProfile.UpdatedAt)

	if err != nil {
		slog.Error("Failed to create profile", "details", err.Error())
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to create profile"})
		return
	}

	c.JSON(http.StatusCreated, newProfile)
}

// GetProfilesHandler handles the retrieval of all financial profiles for a user.
func GetProfilesHandler(c *gin.Context) {
	userID, exists := c.Get("userID")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "User not authenticated"})
		return
	}

	db, ok := c.MustGet("db").(*pgxpool.Pool)
	if !ok {
		c.JSON(http.StatusInternalServerError, gin.H{"status": "error", "message": "database connection not available"})
		return
	}

	rows, err := db.Query(c.Request.Context(), "SELECT id, profile_name, updated_at FROM financial_profiles WHERE user_id = $1 ORDER BY updated_at DESC", userID)
	if err != nil {
		slog.Error("Failed to get profiles", "details", err.Error())
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to retrieve profiles"})
		return
	}
	defer rows.Close()

	type ProfileSummary struct {
		ID          int       `json:"id"`
		ProfileName string    `json:"profile_name"`
		UpdatedAt   time.Time `json:"updated_at"`
	}

	var profiles []ProfileSummary
	for rows.Next() {
		var profile ProfileSummary
		if err := rows.Scan(&profile.ID, &profile.ProfileName, &profile.UpdatedAt); err != nil {
			slog.Error("Failed to scan profile", "details", err.Error())
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to process profiles"})
			return
		}
		profiles = append(profiles, profile)
	}

	if err = rows.Err(); err != nil {
		slog.Error("Error iterating profiles", "details", err.Error())
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to retrieve profiles"})
		return
	}

	c.JSON(http.StatusOK, profiles)
}

// GetProfileHandler handles the retrieval of a specific financial profile.
func GetProfileHandler(c *gin.Context) {
	userID, exists := c.Get("userID")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "User not authenticated"})
		return
	}

	profileID := c.Param("id")

	db, ok := c.MustGet("db").(*pgxpool.Pool)
	if !ok {
		c.JSON(http.StatusInternalServerError, gin.H{"status": "error", "message": "database connection not available"})
		return
	}

	var profile FinancialProfile
	err := db.QueryRow(c.Request.Context(), "SELECT * FROM financial_profiles WHERE id = $1 AND user_id = $2", profileID, userID).Scan(
		&profile.ID, &profile.UserID, &profile.ProfileName, &profile.FullName, &profile.ResidentialAddress, &profile.PhoneNumber,
		&profile.EmploymentStatus, &profile.AnnualGrossIncome, &profile.PayrollFrequency, &profile.EmployerName,
		&profile.EmployerAddress, &profile.EmployerABN, &profile.EmployerACN, &profile.EmployerPhoneNumber,
		&profile.EmployerEmailAddress, &profile.InitialAccountBalance, &profile.AccountBSB,
		&profile.AccountNumber, &profile.AccountName, &profile.SavingsFrequency, &profile.StatementIssueDate,
		&profile.StatementPeriodLength, &profile.StatementStartDate, &profile.StatementEndDate,
		&profile.PreferredSupermarketChain, &profile.PreferredPetrolStationChain,
		&profile.PreferredTelcoProvider, &profile.PreferredInsuranceProvider,
		&profile.IncludeQuarterlyUtilities, &profile.CreatedAt, &profile.UpdatedAt,
	)

	if err != nil {
		if err.Error() == "no rows in result set" {
			c.JSON(http.StatusNotFound, gin.H{"error": "Profile not found"})
		} else {
			slog.Error("Failed to get profile", "details", err.Error())
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to retrieve profile"})
		}
		return
	}

	c.JSON(http.StatusOK, profile)
}

// UpdateProfileHandler handles the updating of a financial profile.
func UpdateProfileHandler(c *gin.Context) {
	userID, exists := c.Get("userID")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "User not authenticated"})
		return
	}

	profileID := c.Param("id")

	var updatedProfile FinancialProfile
	if err := c.ShouldBindJSON(&updatedProfile); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid input"})
		return
	}

	db, ok := c.MustGet("db").(*pgxpool.Pool)
	if !ok {
		c.JSON(http.StatusInternalServerError, gin.H{"status": "error", "message": "database connection not available"})
		return
	}

	result, err := db.Exec(c.Request.Context(),
		`UPDATE financial_profiles SET
			profile_name = $1, full_name = $2, residential_address = $3, phone_number = $4,
			employment_status = $5, annual_gross_income = $6, payroll_frequency = $7, employer_name = $8,
			employer_address = $9, employer_abn = $10, employer_acn = $11, employer_phone_number = $12,
			employer_email_address = $13, initial_account_balance = $14, account_bsb = $15,
			account_number = $16, account_name = $17, savings_frequency = $18, statement_issue_date = $19,
			statement_period_length = $20, statement_start_date = $21, statement_end_date = $22,
			preferred_supermarket_chain = $23, preferred_petrol_station_chain = $24,
			preferred_telco_provider = $25, preferred_insurance_provider = $26,
			include_quarterly_utilities = $27, updated_at = NOW()
		WHERE id = $28 AND user_id = $29`,
		updatedProfile.ProfileName, updatedProfile.FullName, updatedProfile.ResidentialAddress, updatedProfile.PhoneNumber,
		updatedProfile.EmploymentStatus, updatedProfile.AnnualGrossIncome, updatedProfile.PayrollFrequency, updatedProfile.EmployerName,
		updatedProfile.EmployerAddress, updatedProfile.EmployerABN, updatedProfile.EmployerACN, updatedProfile.EmployerPhoneNumber,
		updatedProfile.EmployerEmailAddress, updatedProfile.InitialAccountBalance, updatedProfile.AccountBSB,
		updatedProfile.AccountNumber, updatedProfile.AccountName, updatedProfile.SavingsFrequency, updatedProfile.StatementIssueDate,
		updatedProfile.StatementPeriodLength, updatedProfile.StatementStartDate, updatedProfile.StatementEndDate,
		updatedProfile.PreferredSupermarketChain, updatedProfile.PreferredPetrolStationChain,
		updatedProfile.PreferredTelcoProvider, updatedProfile.PreferredInsuranceProvider,
		updatedProfile.IncludeQuarterlyUtilities, profileID, userID,
	)

	if err != nil {
		slog.Error("Failed to update profile", "details", err.Error())
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to update profile"})
		return
	}

	if result.RowsAffected() == 0 {
		c.JSON(http.StatusNotFound, gin.H{"error": "Profile not found or you don't have permission to update it"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Profile updated successfully"})
}

// DeleteProfileHandler handles the deletion of a financial profile.
func DeleteProfileHandler(c *gin.Context) {
	userID, exists := c.Get("userID")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "User not authenticated"})
		return
	}

	profileID := c.Param("id")

	db, ok := c.MustGet("db").(*pgxpool.Pool)
	if !ok {
		c.JSON(http.StatusInternalServerError, gin.H{"status": "error", "message": "database connection not available"})
		return
	}

	result, err := db.Exec(c.Request.Context(), "DELETE FROM financial_profiles WHERE id = $1 AND user_id = $2", profileID, userID)
	if err != nil {
		slog.Error("Failed to delete profile", "details", err.Error())
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to delete profile"})
		return
	}

	if result.RowsAffected() == 0 {
		c.JSON(http.StatusNotFound, gin.H{"error": "Profile not found or you don't have permission to delete it"})
		return
	}

	c.JSON(http.StatusNoContent, nil)
}
