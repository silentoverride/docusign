# C4 Model: Level 1 - System Context

This diagram provides a high-level overview of the Mock Financial Document Generator, showing how it interacts with its users and other systems. It is intended for a non-technical audience.

```mermaid
graph TD
    subgraph "Users"
        person_user[User]
    end

    subgraph "System"
        system_generator[Mock Financial Document Generator]
    end

    subgraph "External Systems"
        system_google_places[Google Places API]
    end

    person_user -- "Generates financial documents using" --> system_generator
    system_generator -- "Enriches merchant data using" --> system_google_places