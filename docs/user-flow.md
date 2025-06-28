# User Flow Diagram

This diagram illustrates the user's journey through the Mock Financial Document Generator application.

```mermaid
graph TD
    A[Start] --> B{User Account};
    B --> C[Register];
    B --> D[Login];
    C --> E[Input Personal & Financial Data];
    D --> E;
    E --> F{Generate Documents};
    F --> G[View Generated Documents];
    G --> H{Download Documents};
    H --> I[Download as PDF];
    I --> J[End];
    G --> E;