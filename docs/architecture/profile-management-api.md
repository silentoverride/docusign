# Profile Management API Design

## 1. Overview

This document outlines the database schema and API endpoint design for managing user financial profiles, as per tasks 8.1 and 8.3 in Sprint 3. The goal is to allow users to create, view, update, and delete multiple financial profiles associated with their account.

## 2. Database Schema Design (Task 8.1)

The existing database schema is already designed to support a one-to-many relationship between users and financial profiles. Each user can have multiple profiles, and each profile belongs to a single user. No modifications to the table structure are required.

The relevant tables are `users` and `financial_profiles`.

### `users` Table

Stores user account information.

```sql
CREATE TABLE users (
    id SERIAL PRIMARY KEY,
    email VARCHAR(255) UNIQUE NOT NULL,
    password_hash VARCHAR(255) NOT NULL,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP
);
```

### `financial_profiles` Table

Stores the details for each financial profile. The `user_id` column links each profile to a user in the `users` table.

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
    employment_status VARCHAR(50) NOT NULL,
    annual_gross_income NUMERIC(10, 2) NOT NULL,
    payroll_frequency VARCHAR(50) NOT NULL,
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
```

## 3. API Endpoint Design (Task 8.3)

The following RESTful API endpoints will be created to manage financial profiles. All endpoints require user authentication. The user's ID will be extracted from their session/token on the backend to ensure they can only access their own profiles.

---

### Create a New Profile

*   **Endpoint:** `POST /api/profiles`
*   **Description:** Creates a new financial profile for the authenticated user.
*   **Request Body:** `application/json`
    *   The request body should contain all the fields for a financial profile except for `id`, `user_id`, `created_at`, and `updated_at`.
    ```json
    {
      "profile_name": "My Primary Profile",
      "full_name": "John Doe",
      "residential_address": "123 Example St, Sydney NSW 2000",
      "phone_number": "0412345678",
      "employment_status": "Full-time",
      "annual_gross_income": 95000.00,
      "payroll_frequency": "Fortnightly",
      "employer_name": "ACME Corp",
      "employer_address": "456 Business Rd, Sydney NSW 2000",
      "employer_abn": "12345678901",
      "employer_acn": "123456789",
      "employer_phone_number": "0298765432",
      "employer_email_address": "hr@acmecorp.com",
      "initial_account_balance": 5250.75,
      "account_bsb": "062-000",
      "account_number": "12345678",
      "account_name": "John Doe Everyday",
      "savings_frequency": "Fortnightly",
      "statement_issue_date": "2025-07-15",
      "statement_period_length": "3 Months",
      "statement_start_date": "2025-04-15",
      "statement_end_date": "2025-07-15",
      "preferred_supermarket_chain": "Woolworths",
      "preferred_petrol_station_chain": "Shell",
      "preferred_telco_provider": "Telstra",
      "preferred_insurance_provider": "AAMI",
      "include_quarterly_utilities": true
    }
    ```
*   **Success Response:**
    *   **Code:** `201 Created`
    *   **Body:** The newly created financial profile object, including the server-generated `id`.
*   **Error Responses:**
    *   **Code:** `400 Bad Request` - If the request body is invalid or missing required fields.
    *   **Code:** `401 Unauthorized` - If the user is not authenticated.

---

### Get All Profiles for a User

*   **Endpoint:** `GET /api/profiles`
*   **Description:** Retrieves a list of all financial profiles belonging to the authenticated user.
*   **Request Body:** None
*   **Success Response:**
    *   **Code:** `200 OK`
    *   **Body:** An array of financial profile objects. For brevity, this could be a summary view (e.g., `id`, `profile_name`, `updated_at`).
    ```json
    [
      {
        "id": 1,
        "profile_name": "My Primary Profile",
        "updated_at": "2025-06-28T14:30:00Z"
      },
      {
        "id": 2,
        "profile_name": "Investment Property Scenario",
        "updated_at": "2025-06-20T11:00:00Z"
      }
    ]
    ```
*   **Error Responses:**
    *   **Code:** `401 Unauthorized` - If the user is not authenticated.

---

### Get a Specific Profile

*   **Endpoint:** `GET /api/profiles/{id}`
*   **Description:** Retrieves the full details of a specific financial profile by its ID.
*   **Request Body:** None
*   **Success Response:**
    *   **Code:** `200 OK`
    *   **Body:** The full financial profile object.
*   **Error Responses:**
    *   **Code:** `401 Unauthorized` - If the user is not authenticated.
    *   **Code:** `403 Forbidden` - If the user is trying to access a profile that does not belong to them.
    *   **Code:** `404 Not Found` - If a profile with the specified ID does not exist.

---

### Update a Profile

*   **Endpoint:** `PUT /api/profiles/{id}`
*   **Description:** Updates an existing financial profile. This will be a full replacement of the profile data. While not explicitly listed in the sprint plan, this endpoint is essential for fulfilling Task 8.2 (CRUD operations).
*   **Request Body:** `application/json`
    *   The request body should contain the complete financial profile object with the updated fields.
*   **Success Response:**
    *   **Code:** `200 OK`
    *   **Body:** The updated financial profile object.
*   **Error Responses:**
    *   **Code:** `400 Bad Request` - If the request body is invalid.
    *   **Code:** `401 Unauthorized` - If the user is not authenticated.
    *   **Code:** `403 Forbidden` - If the user is trying to update a profile that does not belong to them.
    *   **Code:** `404 Not Found` - If a profile with the specified ID does not exist.

---

### Delete a Profile

*   **Endpoint:** `DELETE /api/profiles/{id}`
*   **Description:** Deletes a specific financial profile by its ID.
*   **Request Body:** None
*   **Success Response:**
    *   **Code:** `204 No Content`
    *   **Body:** None
*   **Error Responses:**
    *   **Code:** `401 Unauthorized` - If the user is not authenticated.
    *   **Code:** `403 Forbidden` - If the user is trying to delete a profile that does not belong to them.
    *   **Code:** `404 Not Found` - If a profile with the specified ID does not exist.