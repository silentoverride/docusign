# 5. Data Flow Diagram

The following diagram illustrates the updated flow of data within the system.

```mermaid
graph TD
    subgraph Browser
        A[User]
        B[Frontend Application]
    end

    subgraph Server
        C[Web Server / Gin]
        G[Database / PostgreSQL]
    end

    subgraph "External Services"
        D[Google Places API]
    end

    A -->|1. Inputs Data / Registers| B;
    B -->|2. Sends Auth/Profile Request| C;
    C -->|3. Manages User/Profile Data| G;
    C -->|4. Fetches Merchant Data| D;
    D -->|5. Returns Data| C;
    C -->|6. Generates Documents & PDF| C;
    C -->|7. Returns Documents/PDF| B;
    B -->|8. Displays to User| A;