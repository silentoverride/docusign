# Frontend Architecture

This document outlines the architecture and design principles for the frontend of the Mock Financial Document Generator application. The frontend is built using Go's `templ` for server-side rendering, with `Alpine.js` for client-side interactivity and `Tailwind CSS` with `DaisyUI` for styling.

## 1. Core Philosophy

Our frontend philosophy is to keep the client-side as simple as possible. We will leverage server-side rendering with `templ` for the initial page load and use Alpine.js for targeted, lightweight interactivity where needed. This approach avoids the complexity of a full-blown single-page application (SPA) framework, resulting in a faster, more maintainable, and SEO-friendly application.

## 2. Technology Stack

*   **HTML Templating:** `templ` (Go)
*   **Styling:** `Tailwind CSS` with the `DaisyUI` component plugin.
*   **Client-Side Interactivity:** `Alpine.js`
*   **Build Tools:** Go's build tools will handle the `templ` compilation. `PostCSS` will be used to process the Tailwind CSS.

## 3. Directory Structure

The frontend source files will be organized within the `/templates` and `/assets` directories.

```
/
├── templates/
│   ├── layouts/
│   │   └── base.templ      # Main layout with <head>, <body>, etc.
│   ├── components/
│   │   ├── button.templ    # Reusable button component
│   │   ├── input.templ     # Reusable input field component
│   │   └── modal.templ     # Reusable modal component
│   └── pages/
│       └── index.templ     # The main page of the application
└── assets/
    ├── css/
    │   └── styles.css      # Main Tailwind CSS file
    └── js/
        └── main.js         # Main JavaScript file for Alpine.js setup
```

## 4. Component Architecture

We will follow a simple, reusable component model.

*   **Layouts:** Define the overall page structure. The `base.templ` will contain the main HTML shell, including the header, footer, and placeholders for page content.
*   **Pages:** Represent full pages of the application. The `index.templ` will contain the main content for the document generation form and display area.
*   **Components:** Small, reusable UI elements (e.g., buttons, inputs, modals). These will be implemented as `templ` components and will accept properties for customization.

## 5. State Management

Given the simplicity of the application, global client-side state management is not necessary. We will use Alpine.js's `x-data` directive to manage the state of individual components directly within the HTML.

*   **Form State:** The state of the main data input form (user inputs, validation status) will be managed by a single `x-data` object on the root of the form element.
*   **UI State:** The state of UI elements (e.g., modal visibility, accordion open/closed status) will be managed by their own `x-data` scopes.

**Example:**

```html
<div x-data="{ isModalOpen: false }">
    <button @click="isModalOpen = true">Open Modal</button>
    <div x-show="isModalOpen">...</div>
</div>
```

## 6. Frontend-Backend Integration

The frontend will interact with the backend primarily through standard HTML form submissions and server-rendered responses.

*   **Data Submission:** The main financial profile form will be submitted via a standard `POST` request. The Go backend will handle the form data, process it, and re-render the page with the results (or validation errors).
*   **API Calls from Alpine.js:** For dynamic actions that do not require a full page reload (e.g., checking a username availability in the future), we will use the `fetch` API directly within Alpine.js expressions.

**Example API Call:**

```html
<div x-data="{ status: '' }">
    <button @click="fetch('/api/status').then(res => res.json()).then(data => status = data.status)">
        Check Status
    </button>
    <p x-text="status"></p>
</div>
```

## 7. Error Handling

*   **Validation Errors:** Server-side validation errors will be rendered directly into the HTML by the Go backend. The `templ` components will be designed to display these error messages next to the corresponding form fields.
*   **API Errors:** Errors from `fetch` calls within Alpine.js will be handled using `.catch()` blocks, and the UI will be updated to show a user-friendly error message.

## 8. Build Process

1.  The `templ` files will be compiled into Go code automatically by the `templ` CLI or during the `go build` process.
2.  The `styles.css` file will be processed by `PostCSS` to generate the final Tailwind CSS output.
3.  The Go web server will serve the generated HTML and the static assets from the `/assets` directory.