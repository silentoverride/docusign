# Database Schema

This document defines the database schema for the Mock Financial Document Generator project. The schema is designed for a PostgreSQL database.

## 1. `users` Table

This table stores user account information for authentication and identification.

```sql
CREATE TABLE users (
    id SERIAL PRIMARY KEY,
    email VARCHAR(255) UNIQUE NOT NULL,
    password_hash VARCHAR(255) NOT NULL,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP
);
```

## 2. `financial_profiles` Table

This table stores the detailed financial and personal data provided by the user to generate documents. Each profile is linked to a user.

```sql
CREATE TABLE financial_profiles (
    id SERIAL PRIMARY KEY,
    user_id INTEGER NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    profile_name VARCHAR(100) NOT NULL,

    -- Personal Information
    full_name VARCHAR(100) NOT NULL,
    residential_address VARCHAR(200) NOT NULL,
    phone_number VARCHAR(20),

    -- Financial Profile
    employment_status VARCHAR(50) NOT NULL, -- Full-time, Part-time, Casual
    annual_gross_income NUMERIC(10, 2) NOT NULL,
    payroll_frequency VARCHAR(50) NOT NULL, -- Weekly, Fortnightly, Monthly
    employer_name VARCHAR(100) NOT NULL,
    employer_address VARCHAR(200) NOT NULL,
    employer_abn VARCHAR(11) NOT NULL,
    employer_acn VARCHAR(9),
    employer_phone_number VARCHAR(20),
    employer_email_address VARCHAR(255),

    -- Bank Account Details
    initial_account_balance NUMERIC(12, 2) NOT NULL,
    account_bsb VARCHAR(7) NOT NULL,
    account_number VARCHAR(10) NOT NULL,
    account_name VARCHAR(50) NOT NULL,
    savings_frequency VARCHAR(50) DEFAULT 'Same as Payroll',

    -- Statement Period
    statement_issue_date DATE NOT NULL,
    statement_period_length VARCHAR(50) NOT NULL,
    statement_start_date DATE,
    statement_end_date DATE,

    -- Optional Customizations
    preferred_supermarket_chain VARCHAR(50) DEFAULT 'Any (Random)',
    preferred_petrol_station_chain VARCHAR(50) DEFAULT 'Any (Random)',
    preferred_telco_provider VARCHAR(50) DEFAULT 'Any (Random)',
    preferred_insurance_provider VARCHAR(50) DEFAULT 'Any (Random)',
    include_quarterly_utilities BOOLEAN DEFAULT TRUE,

    -- Timestamps
    created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP
);

-- Index for faster profile lookups by user
CREATE INDEX idx_financial_profiles_user_id ON financial_profiles(user_id);