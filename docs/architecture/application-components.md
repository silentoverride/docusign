# 3. Application Components

The application will be structured as a monolithic service with clear separation of concerns.

*   **Web Server (Gin):** The entry point for all HTTP requests. It will handle routing, middleware, and request/response handling.
*   **User Service:** Manages user registration, authentication, and profile management. It will interact directly with the database.
*   **Profile Service:** Handles the creation, retrieval, and updating of user-provided financial data.
*   **Transaction Service:** The core logic engine responsible for translating the rules from `transactionRules.md` into Go. It will generate the list of transactions based on the user's profile.
*   **Document Service:** Takes the generated transactions and formats them into HTML for online viewing.
*   **PDF Service:** Converts the HTML representation of the documents into downloadable PDFs using a chosen library.
*   **Database (PostgreSQL):** Persists user data, including credentials (hashed passwords) and saved financial profiles.