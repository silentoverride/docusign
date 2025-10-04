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

// PDFText represents a text element from a PDF.
type PDFText struct {
	Text     string  `json:"text"`
	X        float64 `json:"x"`
	Y        float64 `json:"y"`
	Font     string  `json:"font"`
	FontSize float64 `json:"font_size"`
	Color    string  `json:"color"`
}

// PDFImage represents an image element from a PDF.
type PDFImage struct {
	Data []byte  `json:"-"` // Image data
	X    float64 `json:"x"`
	Y    float64 `json:"y"`
	W    float64 `json:"w"`
	H    float64 `json:"h"`
}

// PDFPage represents a single page of a PDF.
type PDFPage struct {
	Texts  []PDFText  `json:"texts"`
	Images []PDFImage `json:"images"`
	Width  float64    `json:"width"`
	Height float64    `json:"height"`
}

// PDFDocument represents the entire PDF document.
type PDFDocument struct {
	Pages []PDFPage `json:"pages"`
}

// DocumentTemplate represents a document template in the database.
type DocumentTemplate struct {
	ID         int       `json:"id"`
	UserID     int       `json:"user_id"`
	Name       string    `json:"name"`
	HTML       string    `json:"html"`
	Fidelity   float64   `json:"fidelity"`
	CreatedAt  time.Time `json:"created_at"`
	UpdatedAt  time.Time `json:"updated_at"`
}

// CreateDocumentTemplateInput defines the structure for creating a document template.
type CreateDocumentTemplateInput struct {
	Name string  `json:"name" binding:"required"`
	HTML string  `json:"html" binding:"required"`
	Fidelity float64 `json:"fidelity" binding:"required"`
}

// LoginUserInput defines the structure for user login requests.
type LoginUserInput struct {
	Email    string `json:"email" binding:"required,email"`
	Password string `json:"password" binding:"required"`
}
