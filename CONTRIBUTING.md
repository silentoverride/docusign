# Contributing to the Mock Financial Document Generator

Thank you for your interest in contributing! This document outlines the standards and procedures for contributing to this project to ensure a smooth and consistent development process.

## 1. Getting Started: Local Development Environment

Our development environment is fully containerized using Docker and Docker Compose, which simplifies setup and ensures consistency.

### Prerequisites

*   Docker
*   Docker Compose
*   Go (for running `templ` commands locally if needed)
*   Node.js and npm (for managing frontend dependencies)

### Setup and Running the Application

1.  **Clone the repository:**
    ```bash
    git clone <repository-url>
    cd <repository-directory>
    ```

2.  **Environment Variables:**
    Create a `.env` file in the root of the project by copying the example file:
    ```bash
    cp .env.example .env
    ```
    Populate the `.env` file with the necessary values, such as your Google Places API key and database credentials.

3.  **Build and Run with Docker Compose:**
    This single command will build the Go application, start the PostgreSQL database, and run the application.
    ```bash
    docker-compose up --build
    ```

4.  **Access the Application:**
    The application will be available at `http://localhost:8080`.

## 2. Coding Standards

### Go (Backend)

*   **Formatting:** All Go code **must** be formatted with `gofmt`. Most IDEs can be configured to do this automatically on save.
*   **Linting:** We use `golangci-lint`. Before committing, run `golangci-lint run` to check for issues.
*   **Naming Conventions:**
    *   Use `camelCase` for private variables and functions.
    *   Use `PascalCase` for exported (public) variables and functions.
    *   Keep names short but descriptive.
*   **Error Handling:** Errors must not be discarded. They should be handled and returned up the call stack. Use the `errors` package to wrap errors for context.
*   **Comments:** Add comments to explain complex or non-obvious logic. All public functions should have a comment explaining their purpose.

### Templ (Frontend Templates)

*   **Formatting:** Use the `templ fmt` command to format all `.templ` files.
*   **Component Design:** Components should be small and reusable. Avoid putting complex logic directly in templates; it should reside in the Go handlers.

### Alpine.js (Frontend Interactivity)

*   Keep Alpine.js usage minimal and focused on UI interactivity.
*   For complex state, consider moving the logic into a dedicated JavaScript function in `assets/js/main.js`.

## 3. Commit Message Guidelines

We follow the [Conventional Commits](https://www.conventionalcommits.org/en/v1.0.0/) specification. This creates a more readable commit history and allows for automated changelog generation.

**Format:** `<type>(<scope>): <subject>`

*   **Types:** `feat`, `fix`, `docs`, `style`, `refactor`, `test`, `chore`, `ci`
*   **Scope (optional):** The part of the codebase you're changing (e.g., `api`, `auth`, `ui`).
*   **Subject:** A short, imperative-tense description of the change.

**Examples:**
*   `feat(api): add endpoint for user profile creation`
*   `fix(ui): correct validation message on registration form`
*   `docs(readme): update setup instructions`

## 4. Contribution Workflow

1.  **Create an Issue:** Before starting work on a new feature or bugfix, please create an issue to discuss the proposed changes.
2.  **Create a Feature Branch:** Create a new branch from `main` for your work.
    ```bash
    git checkout -b feat/my-new-feature
    ```
3.  **Develop:** Make your changes, adhering to the coding standards and commit guidelines.
4.  **Test:** Write the necessary unit and integration tests for your changes and ensure all existing tests pass.
5.  **Submit a Pull Request:** Push your branch to the repository and open a pull request against the `main` branch.
    *   Provide a clear description of the changes in the pull request.
    *   Link the pull request to the corresponding issue.
6.  **Code Review:** Another developer will review your code, provide feedback, and approve the changes.
7.  **Merge:** Once approved, your pull request will be merged into the `main` branch.