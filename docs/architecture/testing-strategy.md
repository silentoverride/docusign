# Testing Strategy

This document outlines the comprehensive testing strategy for the Mock Financial Document Generator project. The goal is to ensure the application is reliable, robust, and meets all specified requirements by implementing a multi-layered testing approach.

## 1. Testing Philosophy

Quality is a shared responsibility. Our testing strategy is designed to catch bugs early, prevent regressions, and provide confidence in every deployment. We will follow a testing pyramid model, with a strong foundation of unit tests, a solid layer of integration tests, and targeted end-to-end tests for critical user flows.

## 2. Testing Levels and Scope

### 2.1. Unit Testing

*   **Purpose:** To verify the functionality of individual components or functions in isolation.
*   **Scope:**
    *   **Backend (Go):** All public functions, especially those containing business logic, should be unit-tested.
        *   **`auth.go`:**
            *   Test `hashPassword` and `verifyPassword` for correctness.
            *   Test `generateJWT` to ensure it creates a valid token with the correct claims.
            *   Test `authMiddleware` by mocking requests with valid, invalid, and missing tokens.
        *   **`handlers.go`:**
            *   Test `RegisterUserHandler` with various inputs (valid, invalid email, missing fields) and mock the database interaction to verify that the correct user data is being inserted.
            *   Test `LoginUserHandler` with correct and incorrect credentials, mocking the database to return users or errors as needed.
    *   **Frontend (Alpine.js & htmx.org):** Given the current frontend stack, most of the logic is declarative. However, any custom JavaScript functions in `assets/scripts.js` should be unit-tested.
*   **Tools:**
    *   **Backend:** Go's built-in `testing` package, along with `stretchr/testify` for assertions (`testify/assert`) and mocking (`testify/mock`).
    *   **Frontend:** `Vitest` is recommended for its speed and simplicity. It can be used to test any standalone JavaScript functions.

### 2.2. Integration Testing

*   **Purpose:** To verify the interaction between different components of the system.
*   **Scope:**
    *   **Backend (Go):**
        *   **API Endpoint Tests:** Test the full request/response cycle of each API endpoint using `net/http/httptest`. These tests will interact with a real, but temporary, test database to ensure the entire flow is working as expected.
            *   **Example:** For the `POST /api/register` endpoint, a test would send a request with a new user's data, and then assert that the response has a `201 Created` status code and that the user is actually created in the test database.
        *   **Service-to-Database Tests:** Verify that the application's services correctly interact with the PostgreSQL database.
            *   **Example:** A test for the `CreateProfileHandler` would involve calling the handler, and then querying the test database directly to confirm that a new financial profile record was inserted with the correct data.
*   **Tools:**
    *   **Backend:** Go's `net/http/httptest` package for testing HTTP handlers. A separate test database should be managed via Docker Compose, with a dedicated `docker-compose.test.yml` file to ensure a clean and isolated environment for each test run.

### 2.3. End-to-End (E2E) Testing

*   **Purpose:** To simulate real user scenarios and validate the entire application workflow from the user's perspective.
*   **Scope:**
    *   **Happy Path Scenarios:**
        *   **User Onboarding:** A new user can visit the site, register for an account, log in, and be redirected to the profile creation page.
        *   **Full Document Generation Flow:** A logged-in user can create a new financial profile, fill out all the required fields, submit the form, and see the generated bank statement and payslips on the results page.
    *   **Edge Cases and Error Conditions:**
        *   **Invalid Form Submission:** Test that submitting the profile form with missing or invalid data displays appropriate error messages.
        *   **Unauthorized Access:** Verify that unauthenticated users are redirected from protected pages (like the profile page) to the login page.
*   **Tools:** `Playwright` is recommended for its modern architecture, cross-browser support, and powerful features like auto-waits and tracing. It will allow for robust and reliable E2E tests.

## 3. Code Coverage

While not a perfect metric, code coverage provides a useful baseline for testing thoroughness. We will aim for the following coverage targets:

*   **Unit Tests:** **>80%** for all backend services.
*   **Integration Tests:** Coverage will be measured by the number of API endpoints and user flows tested, aiming for **100%** coverage of all defined API endpoints.

## 4. Continuous Integration (CI)

All tests (unit and integration) will be automatically executed in our CI/CD pipeline for every pull request. A pull request cannot be merged unless all tests pass and the code coverage targets are met. E2E tests will be run against the staging environment after each successful deployment.

## 5. Key Components to Test

Based on the codebase analysis, the following components and functionalities are critical and require thorough testing:

*   **User Authentication:**
    *   User registration with valid and invalid data.
    *   User login with correct and incorrect credentials.
    *   JWT generation and validation.
    *   Password hashing and verification logic.
    *   Authentication middleware protecting routes.

*   **Financial Profile Management:**
    *   CRUD (Create, Read, Update, Delete) operations for financial profiles.
    *   Data validation for all fields in the financial profile form.
    *   Correct association between users and their financial profiles.

*   **Document Generation:**
    *   Generation of bank statements and payslips based on profile data.
    *   Correct calculations for income, expenses, and taxes.
    *   Accurate formatting of the generated documents.

*   **API Endpoints:**
    *   All public and authenticated API endpoints.
    *   Correct HTTP status codes and response payloads.
    *   Error handling for invalid requests and server errors.

*   **Database Interactions:**
    *   Correctness of SQL queries.
    *   Data integrity and constraints.
    *   Transactions and rollbacks.