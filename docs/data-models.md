# Data Models

This document provides a detailed definition of the core data structures used in the Mock Financial Document Generator application. These models serve as a single source of truth for the database schema, API contracts, and backend logic.

## 1. User Model

The `User` model represents an authenticated user of the application.

**Go Struct Definition (`models.go`):**
```go
type User struct {
	ID           int       `json:"id"`
	Email        string    `json:"email"`
	PasswordHash string    `json:"-"`
	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`
}
```

**Fields:**

| Field | Data Type | Description | Validation |
| :--- | :--- | :--- | :--- |
| `ID` | integer | The unique identifier for the user (Primary Key). | Auto-incrementing integer. |
| `Email` | string | The user's email address, used for login. | Required, must be a valid email format. |
| `PasswordHash` | string | The user's securely hashed password (using bcrypt). | Required, not exposed in API responses. |
| `CreatedAt` | timestamp | The timestamp when the user was created. | Automatically set on creation. |
| `UpdatedAt` | timestamp | The timestamp when the user was last updated. | Automatically set on update. |

---

## 2. Financial Profile Model

The `FinancialProfile` model stores all the user-provided data required to generate the mock financial documents.

**Go Struct Definition (`models.go`):**
```go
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
```

**Fields:**

| Field | Data Type | Description | Validation |
| :--- | :--- | :--- | :--- |
| `ID` | integer | The unique identifier for the profile (Primary Key). | Auto-incrementing integer. |
| `UserID` | integer | Foreign key linking to the `User` model. | Required. |
| `ProfileName` | string | A user-defined name for the profile. | Required, min 3 chars, max 50 chars. |
| `FullName` | string | The full name to appear on documents. | Required, min 3 chars, max 100 chars. |
| `ResidentialAddress` | string | The residential address for documents. | Required, min 10 chars, max 200 chars. |
| `PhoneNumber` | string | The user's phone number. | Optional, must be a valid Australian format. |
| `EmploymentStatus` | string | The user's employment type. | Required. Enum: `Full-time`, `Part-time`, `Casual`. |
| `AnnualGrossIncome` | float | The user's annual gross income. | Required, positive number between 20k-500k. |
| `PayrollFrequency` | string | The frequency of salary payments. | Required. Enum: `Weekly`, `Fortnightly`, `Monthly`. |
| `EmployerName` | string | The name of the user's employer. | Required, min 3 chars, max 100 chars. |
| `EmployerAddress` | string | The address of the user's employer. | Required, min 10 chars, max 200 chars. |
| `EmployerABN` | string | The employer's Australian Business Number. | Required, must be 11 digits. |
| `InitialAccountBalance` | float | The starting balance for the bank statement. | Required, between -10k and 100k. |
| `AccountBSB` | string | The bank account's BSB number. | Required, must be 6 digits (e.g., `XXX-XXX`). |
| `AccountNumber` | string | The bank account number. | Required, min 6 digits, max 10 digits. |
| `AccountName` | string | The name of the bank account. | Required, min 3 chars, max 50 chars. |
| `StatementIssueDate` | timestamp | The date the statement is generated. | Required, cannot be in the future. |
| `StatementStartDate` | timestamp | The start date for the statement period. | Required. |
| `StatementEndDate` | timestamp | The end date for the statement period. | Required, must be after start date. |
| `CreatedAt` | timestamp | The timestamp when the profile was created. | Automatically set on creation. |
| `UpdatedAt` | timestamp | The timestamp when the profile was last updated. | Automatically set on update. |