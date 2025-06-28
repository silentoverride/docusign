package main

import "time"

// User represents a user in the database.
type User struct {
	ID           int       `json:"id"`
	Email        string    `json:"email"`
	PasswordHash string    `json:"-"`
	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`
}

// UserResponse defines the structure for user responses, omitting sensitive data.
type UserResponse struct {
	ID        int       `json:"id"`
	Email     string    `json:"email"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// FinancialProfile represents a financial profile in the database.
type FinancialProfile struct {
	ID                          int       `json:"id"`
	UserID                      int       `json:"user_id"`
	ProfileName                 string    `json:"profile_name"`
	FullName                    string    `json:"full_name"`
	ResidentialAddress          string    `json:"residential_address"`
	PhoneNumber                 string    `json:"phone_number"`
	EmploymentStatus            string    `json:"employment_status"`
	AnnualGrossIncome           float64   `json:"annual_gross_income"`
	PayrollFrequency            string    `json:"payroll_frequency"`
	EmployerName                string    `json:"employer_name"`
	EmployerAddress             string    `json:"employer_address"`
	EmployerABN                 string    `json:"employer_abn"`
	EmployerACN                 string    `json:"employer_acn"`
	EmployerPhoneNumber         string    `json:"employer_phone_number"`
	EmployerEmailAddress        string    `json:"employer_email_address"`
	InitialAccountBalance       float64   `json:"initial_account_balance"`
	AccountBSB                  string    `json:"account_bsb"`
	AccountNumber               string    `json:"account_number"`
	AccountName                 string    `json:"account_name"`
	SavingsFrequency            string    `json:"savings_frequency"`
	StatementIssueDate          time.Time `json:"statement_issue_date"`
	StatementPeriodLength       string    `json:"statement_period_length"`
	StatementStartDate          time.Time `json:"statement_start_date"`
	StatementEndDate            time.Time `json:"statement_end_date"`
	PreferredSupermarketChain   string    `json:"preferred_supermarket_chain"`
	PreferredPetrolStationChain string    `json:"preferred_petrol_station_chain"`
	PreferredTelcoProvider      string    `json:"preferred_telco_provider"`
	PreferredInsuranceProvider  string    `json:"preferred_insurance_provider"`
	IncludeQuarterlyUtilities   bool      `json:"include_quarterly_utilities"`
	CreatedAt                   time.Time `json:"created_at"`
	UpdatedAt                   time.Time `json:"updated_at"`
}

// RegisterUserInput defines the structure for user registration requests.
type RegisterUserInput struct {
	Email    string `json:"email" binding:"required,email"`
	Password string `json:"password" binding:"required"`
}

// LoginUserInput defines the structure for user login requests.
type LoginUserInput struct {
	Email    string `json:"email" binding:"required,email"`
	Password string `json:"password" binding:"required"`
}
