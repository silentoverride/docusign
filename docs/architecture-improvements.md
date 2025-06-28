# System Architecture v2: Mock Financial Document Generator

## 1. Introduction

This document provides a comprehensive overview of the system architecture for the Mock Financial Document Generator. It consolidates and refines the information from various source documents to serve as a single source of truth for the development team. The goal is to build a robust, maintainable, and scalable application.

## 2. Architectural Style

The application will be developed as a **modular monolith**. This approach provides the simplicity of a single deployment unit while enforcing a clean separation of concerns between different parts of the application. Each "service" described below will be implemented as a distinct package within the Go application, with clear boundaries and interfaces. This design will facilitate future evolution, allowing for the potential extraction of services into microservices if required.

## 3. Technology Stack

*   **Backend:** Go (Golang) with the Gin HTTP web framework.
*   **Frontend:** Server-side rendered HTML using `templ`, with `Alpine.js` for client-side interactivity.
*   **Styling:** `Tailwind CSS` with the `DaisyUI` component plugin.
*   **Database:** PostgreSQL for storing user accounts and financial profiles.
*   **PDF Generation:** A Go library that interfaces with a headless Chromium instance (e.g., `chromedp`). This approach is chosen to ensure high-fidelity conversion from HTML+CSS to PDF.
*   **Containerization:** Docker and Docker Compose.
*   **External APIs:** Google Places API for enriching merchant data.

## 4. Application Components

The application is composed of the following core components:

### 4.1. Web Server (Gin)

*   **Responsibility:** The entry point for all HTTP requests. It handles routing, middleware (logging, authentication), and request/response lifecycle.
*   **Package:** `main` and `server`

### 4.2. User Service

*   **Responsibility:** Manages all aspects of user identity, including registration, authentication (login/logout), and session management. It is the sole owner of the `User` model.
*   **Package:** `users`
*   **Key Functions:** `RegisterUser`, `AuthenticateUser`, `HashPassword`, `VerifyPassword`.

### 4.3. Profile Service

*   **Responsibility:** Manages the creation, retrieval, updating, and deletion (CRUD) of financial profiles. It owns the `FinancialProfile` model and ensures that all profile data is valid and associated with a user.
*   **Package:** `profiles`
*   **Key Functions:** `CreateProfile`, `GetProfileByID`, `UpdateProfile`.

### 4.4. Transaction Service

*   **Responsibility:** This is the core business logic engine. It takes a `FinancialProfile` as input and generates a list of transactions based on the rules defined in `transactionRules.md`. This service will be stateless; it calculates transactions on-demand and does not persist them.
*   **Package:** `transactions`
*   **Sub-components:**
    *   **Rule Engine (Hybrid Model):** The engine's logic will be split into two parts for maximum flexibility and robustness:
        *   **Go-based Rule Implementations:** The core *behaviors* of different rule types (e.g., `processFixedDateRule`, `processProbabilisticRule`) will be implemented in Go. This provides compile-time safety and high performance.
        *   **Configuration-driven Rule Parameters:** The specific *parameters* for each transaction (e.g., amounts, dates, probabilities, description templates) will be defined in an external `rules.yaml` file. This file will be loaded on application startup. This approach allows for easy tuning of the simulation's logic without requiring a full recompile and redeployment of the application.
    *   **Transaction Generator:** Orchestrates the rule engine, iterating through the statement period and generating transactions chronologically.
    *   **Merchant Service:** A sub-component responsible for fetching and caching merchant data from the Google Places API to avoid redundant calls.
*   **Key Functions:** `GenerateTransactions(profile FinancialProfile) ([]Transaction, error)`.

### 4.5. Document Service

*   **Responsibility:** Takes the generated list of transactions and the user's profile data and formats it into an HTML document for online viewing. It will use the `templ` components to render the final output.
*   **Package:** `documents`
*   **Key Functions:** `GenerateHTMLStatement(profile FinancialProfile, transactions []Transaction) (string, error)`.

### 4.6. PDF Service

*   **Responsibility:** Converts the HTML representation of a financial document into a downloadable PDF. This service will use a headless browser (Chromium) to ensure the generated PDF is a pixel-perfect representation of the web view. This approach guarantees that all CSS styles are correctly applied.
*   **Package:** `pdf`
*   **Key Functions:** `GeneratePDFFromHTML(htmlContent string) ([]byte, error)`.

### 4.7. Database (PostgreSQL)

*   **Responsibility:** Persists the `users` and `financial_profiles` tables. All database interactions will be handled through a dedicated `database` package that provides a clean data access layer.

## 5. Data Flow Diagram

The following diagram illustrates the flow of data between the components within the monolith.

```mermaid
graph TD
    subgraph Browser
        A[User]
    end

    subgraph "Monolithic Application"
        B[Web Server / Gin]
        C[User Service]
        D[Profile Service]
        E[Transaction Service]
        F[Document Service]
        G[PDF Service]
        H[Database / PostgreSQL]
    end

    subgraph "External Services"
        I[Google Places API]
    end

    A -->|1. HTTP Request (e.g., /register, /profile)| B
    B -->|2. Auth Middleware| C
    C -->|3. CRUD User| H
    B -->|4. Profile Operations| D
    D -->|5. CRUD Profile| H
    B -->|6. Generate Document Request| E
    E -->|7. Fetch Merchant Data| I
    I -->|8. Return Data| E
    E -->|9. Generate Transactions| F
    F -->|10. Generate HTML| G
    G -->|11. Generate PDF| B
    B -->|12. Return HTML/PDF Response| A
```

## 6. Frontend Architecture

The frontend will be server-side rendered using `templ`, with minimal client-side JavaScript powered by `Alpine.js`. This approach, detailed in `docs/architecture/frontend-architecture.md`, ensures a fast and simple user experience.

## 7. Security Considerations

*   **Authentication:** Passwords will be hashed using `bcrypt`. Secure, HTTP-only cookies will be used for session management.
*   **API Keys:** The Google Places API key will be stored as an environment variable and accessed only by the `Transaction Service`.
*   **Data Validation:** Rigorous validation will be applied at the service layer for all incoming data to prevent invalid data from reaching the database.

## 8. Testing Strategy

The testing strategy will follow the pyramid model outlined in `docs/architecture/testing-strategy.md`:
*   **Unit Tests:** Each service package will have extensive unit tests with a target coverage of >80%.
*   **Integration Tests:** The interaction between services and the database will be tested using a dedicated test database.
*   **E2E Tests:** Critical user flows, such as registration and full document generation, will be tested using Playwright.

## 9. Future Evolution

The modular monolithic architecture is designed for future scalability. If the application's load increases significantly, the following services could be extracted into their own microservices with minimal refactoring:

*   **`Transaction Service`:** As the most computationally intensive component, it could be scaled independently.
*   **`PDF Service`:** PDF generation can be resource-heavy, making it a good candidate for extraction.

By defining clear service boundaries now, we pave the way for a smooth transition to a microservices architecture if and when it becomes necessary.

## 10. Proposed Architectural Improvements

This section outlines potential refinements to the architecture to further enhance its robustness, scalability, and maintainability.

### 10.1. Asynchronous PDF Generation

**Observation:** The current data flow (Section 5) implies a synchronous PDF generation process, where the user's HTTP request is held open until the PDF is created. This can lead to long response times and potentially timeout errors for complex documents.

**Recommendation:** Implement an asynchronous workflow for the `PDF Service`.
1.  When a user requests a PDF, the `PDF Service` is triggered as a background job.
2.  The API immediately returns a `202 Accepted` response to the user, perhaps with a link to a status page or a job ID.
3.  Once the PDF is generated, the user can be notified via a websocket notification, or they can poll a status endpoint.
4.  This decouples the resource-intensive PDF generation from the user-facing web server, significantly improving responsiveness. For the monolithic approach, this can be achieved using a simple Go channel-based worker pool. If the service is extracted, a dedicated message queue (e.g., RabbitMQ, NATS) would be appropriate.

### 10.2. Centralized Configuration Management

**Observation:** Configuration is handled via multiple mechanisms (environment variables for API keys, a `rules.yaml` file for transaction logic).

**Recommendation:** Adopt a unified configuration management library like [Viper](https://github.com/spf13/viper). This provides a single, consistent way to manage application configuration from various sources, including files (YAML, JSON, etc.), environment variables, and command-line flags, with a clear order of precedence. This simplifies managing the application across different environments (dev, test, prod).

### 10.3. Structured Logging and Error Handling

**Observation:** The architecture does not specify a formal strategy for application-wide logging and error handling.

**Recommendation:**
*   **Structured Logging:** Implement structured logging using a library like Go's native `slog` or `zerolog`. Outputting logs in a machine-readable format like JSON is crucial for efficient parsing, searching, and analysis with log aggregation tools.
*   **Error Handling:** Define a clear strategy for how errors are handled. This includes how errors are propagated up from service layers, how they are logged (with context and stack traces where appropriate), and how they are consistently mapped to user-facing HTTP status codes in the web layer.

### 10.4. Explicit Package Structure

**Observation:** While the architecture promotes modularity, the project's file structure could more strongly enforce this separation.

**Recommendation:** Adopt a more domain-oriented package structure that aligns with Go best practices. This reinforces the modular design and improves code discoverability. A suggested layout:
```
/cmd/server/          # Main application entrypoint
/internal/            # Private application code
    /user/            # User Service components
    /profile/         # Profile Service components
    /transaction/     # Transaction Service components
    /document/        # Document Service components
    /pdf/             # PDF Service components
    /platform/        # Core platform concerns
        /database/
        /log/
        /config/
/web/                 # Web-specific components
    /handlers/        # HTTP handlers
    /templates/       # Server-side templates
/api/                 # API contracts (e.g., OpenAPI specs)
```

### 10.5. Defined Caching Strategy

**Observation:** The `Merchant Service` correctly identifies the need for caching data from the Google Places API.

**Recommendation:** The document should explicitly define the caching strategy.
*   **Initial Strategy:** For the monolith, an in-memory cache (e.g., using a library like `go-cache`) with a sensible Time-To-Live (TTL) is a sufficient starting point.
*   **Future Evolution:** The document should note that if the `Transaction Service` is extracted into its own microservice, this in-memory cache would become a bottleneck. At that point, it would need to be replaced with a distributed cache like Redis to ensure cache coherency across multiple instances of the service.