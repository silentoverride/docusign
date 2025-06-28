# 5. User Flow

The user journey is as follows:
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