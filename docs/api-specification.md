# API Specification

This document defines the RESTful API for the Mock Financial Document Generator.

## 1. General Principles

*   The API base path is `/api/v1`.
*   All responses will be in JSON format.
*   Authentication is handled via secure HTTP-only session cookies, which are set upon successful login.
*   Successful responses will have a `2xx` status code.
*   Client errors will have a `4xx` status code and include an error message.
*   Server errors will have a `5xx` status code.

## 2. Authentication Endpoints

### `POST /auth/register`

*   **Description:** Creates a new user account.
*   **Request Body:**
    ```json
    {
      "email": "user@example.com",
      "password": "a-strong-password"
    }
    ```
*   **Success Response (201 Created):**
    ```json
    {
      "id": 1,
      "email": "user@example.com",
      "created_at": "2025-06-28T10:30:00Z"
    }
    ```
*   **Error Response (400 Bad Request):**
    ```json
    {
      "error": "Invalid input: email is already registered."
    }
    ```

### `POST /auth/login`

*   **Description:** Authenticates a user and starts a session.
*   **Request Body:**
    ```json
    {
      "email": "user@example.com",
      "password": "a-strong-password"
    }
    ```
*   **Success Response (200 OK):**
    *   Sets a session cookie.
    ```json
    {
      "message": "Login successful."
    }
    ```
*   **Error Response (401 Unauthorized):**
    ```json
    {
      "error": "Invalid credentials."
    }
    ```

### `POST /auth/logout`

*   **Description:** Terminates the user's session.
*   **Success Response (200 OK):**
    *   Clears the session cookie.
    ```json
    {
      "message": "Logout successful."
    }
    ```

## 3. Financial Profile Endpoints

These endpoints require an active user session.

### `POST /profiles`

*   **Description:** Creates a new financial profile for the logged-in user.
*   **Request Body:** (Fields from `financial_profiles` table, excluding `id`, `user_id`, and timestamps)
    ```json
    {
      "profile_name": "My First Profile",
      "full_name": "John Doe",
      "residential_address": "123 Main St, Sydney, NSW 2000",
      // ... other fields from user-input-spec.md
    }
    ```
*   **Success Response (201 Created):** Returns the newly created profile.

### `GET /profiles`

*   **Description:** Retrieves a list of all financial profiles for the logged-in user.
*   **Success Response (200 OK):**
    ```json
    [
      {
        "id": 1,
        "user_id": 1,
        "profile_name": "My First Profile",
        "created_at": "2025-06-28T10:35:00Z"
      }
    ]
    ```

### `GET /profiles/{profileId}`

*   **Description:** Retrieves a single financial profile by its ID.
*   **Success Response (200 OK):** Returns the full profile details.
*   **Error Response (404 Not Found):**
    ```json
    {
      "error": "Profile not found."
    }
    ```

### `PUT /profiles/{profileId}`

*   **Description:** Updates an existing financial profile.
*   **Request Body:** The full profile object with updated fields.
*   **Success Response (200 OK):** Returns the updated profile.

### `DELETE /profiles/{profileId}`

*   **Description:** Deletes a financial profile.
*   **Success Response (204 No Content):**

## 4. Document Generation Endpoint

### `POST /profiles/{profileId}/generate`

*   **Description:** Generates the financial documents (bank statement and payslips) for a specific profile.
*   **Request Body:** (Optional) Can include overrides for the generation process.
    ```json
    {
      "output_format": "pdf" // or "html"
    }
    ```
*   **Success Response (200 OK):**
    *   If `output_format` is `pdf`, the response will be the PDF file (`Content-Type: application/pdf`).
    *   If `output_format` is `html`, the response will be a JSON object containing the HTML content.
    ```json
    {
      "bank_statement_html": "<html>...</html>",
      "payslips_html": ["<html>...</html>", "..."]
    }