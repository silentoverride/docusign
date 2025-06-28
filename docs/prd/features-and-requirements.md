# 4. Features and Requirements

## Epic: User Account Management

**Feature: User Registration and Login**
*   **User Story:** As a new user, I want to create an account with my email and password so that I can securely access the application and save my profiles. As a returning user, I want to log in to access my dashboard.
*   **Requirements:**
    *   (FR-001) Users must be able to register using a valid email and password.
    *   (FR-002) Users must be able to log in and log out.
    *   (FR-003) Passwords must be securely hashed and stored.
    *   The system shall provide clear error messages for invalid login attempts or registration issues.
*   **API Endpoints:** `POST /auth/register`, `POST /auth/login`, `POST /auth/logout`

## Epic: Financial Profile Creation & Management

**Feature: Create and Manage Financial Profiles**
*   **User Story:** As a user, I want to be able to enter my personal, financial, and employment details into a clear form so that the system can generate a realistic financial profile. I also want to be able to save, view, update, and delete my profiles.
*   **Requirements:**
    *   (FR-004, FR-005) The system must provide a form for inputting all personal and financial data as specified in [`docs/user-input-spec.md`](docs/user-input-spec.md).
    *   (FR-006) All user inputs must be validated according to the rules in [`docs/user-input-spec.md`](docs/user-input-spec.md).
    *   Users must be able to create multiple named profiles.
    *   Users must be able to view a list of their saved profiles.
    *   Users must be able to select a profile to view, edit, or delete its details.
*   **API Endpoints:** `POST /profiles`, `GET /profiles`, `GET /profiles/{profileId}`, `PUT /profiles/{profileId}`, `DELETE /profiles/{profileId}`

## Epic: Document Generation and Handling

**Feature: Generate Financial Documents**
*   **User Story:** As a user, I want to click a button to generate a full set of financial documents based on my provided data, so that I can receive a mock bank statement and five corresponding payslips.
*   **Requirements:**
    *   (FR-008) The system must generate a mock bank statement based on the user's profile and the logic defined in [`docs/transactionRules.md`](docs/transactionRules.md).
    *   (FR-009) The system must generate five mock payslips that are consistent with the income transactions on the bank statement.
    *   (FR-010) Transaction generation must be dynamic, simulating income, savings, fixed debits, variable expenses, and probabilistic spending.
    *   (FR-011) The system will use the Google Places API to fetch real-world merchant data based on the user's specified locations to enhance realism.
    *   (FR-012) Salary, taxes, and deductions will be calculated based on Australian financial regulations as specified in [`docs/user-input-spec.md`](docs/user-input-spec.md:115).
*   **API Endpoint:** `POST /profiles/{profileId}/generate`

**Feature: View and Download Documents**
*   **User Story:** As a user, I want to preview the generated documents within the application and download them as a single PDF file.
*   **Requirements:**
    *   (FR-013) Users must be able to view the generated bank statement and all five payslips in a clean, readable HTML format within the web application.
    *   (FR-014) Users must be able to export and download the complete set of documents as a single, bundled PDF file.