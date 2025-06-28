# Master Prompt for AI Frontend Generation: Mock Financial Document Generator

## 1. High-Level Goal

The primary objective is to create a responsive, single-page web application for a "Mock Financial Document Generator". The application will feature a comprehensive, multi-section form for users to input their personal and financial data. Based on this data, the application will display generated mock financial documents (bank statements and payslips). The entire user interface should be built as a single, well-structured HTML file using modern web standards.

## 2. Detailed, Step-by-Step Instructions

You are to generate the complete HTML structure for the user interface in a single file. The application should be designed with a mobile-first approach and be fully responsive for tablet and desktop views.

**File Structure:**
- Create one single file: `index.html`.
- This file must contain all necessary HTML, CSS (via CDN), and JavaScript (via CDN).

**Styling and Frameworks:**
- **CSS:** Use **Tailwind CSS** for all styling. Include it via the official CDN link in the `<head>`.
- **UI Components:** Use the **DaisyUI** component library (included with the Tailwind CDN) to style all form elements, buttons, cards, and other UI components for a clean and modern look.
- **Interactivity:** Use **Alpine.js** for all client-side interactivity. Include it via the official CDN link in the `<head>`.

**Page Layout:**
1.  **Header:**
    *   Create a simple, clean header with the application title: "Docusign - Mock Financial Document Generator".
    *   Include "Login" and "Register" buttons on the right side.
2.  **Main Content Area:**
    *   The main area will be divided into two primary columns for desktop view:
        *   **Left Column (2/3 width):** The main data input form.
        *   **Right Column (1/3 width):** A section to display generated documents.
    *   On mobile, these columns should stack vertically.

**Left Column: The Data Input Form**
- The form should be organized into collapsible sections (accordions) using DaisyUI's `collapse` component. This is critical for managing the large number of fields.

**Section 1: Personal Information (Accordion Item)**
- **Title:** "Step 1: Personal Information"
- **Fields:**
    - `Full Name` (Text Input)
    - `Residential Address` (Textarea)
    - `Email Address` (Email Input)
    - `Phone Number` (Text Input)

**Section 2: Financial & Employment Profile (Accordion Item)**
- **Title:** "Step 2: Financial & Employment Profile"
- **Fields:**
    - `Employment Status` (Select/Dropdown: Full-time, Part-time, Casual)
    - `Annual Gross Income` (Number Input, with `$` prefix)
    - `Payroll Frequency` (Select/Dropdown: Weekly, Fortnightly, Monthly)
    - `Employer Name` (Text Input)
    - `Employer Address` (Textarea)
    - `Employer ABN` (Text Input)
    - `Initial Account Balance` (Number Input, with `$` prefix)
    - `Account BSB` (Text Input, format `XXX-XXX`)
    - `Account Number` (Text Input)
    - `Account Name` (Text Input)

**Section 3: Statement Period (Accordion Item)**
- **Title:** "Step 3: Statement Period"
- **Fields:**
    - `Statement Issue Date` (Date Picker)
    - `Statement Period Length` (Select/Dropdown: 1 Month, 3 Months, 6 Months, 12 Months, Custom). This field should default to '1 Month'.
    - `Statement Start Date` (Date Picker, disabled by default. Enable only when "Custom" is selected in `Statement Period Length` using Alpine.js).
    - `Statement End Date` (Date Picker, disabled by default. Enable only when "Custom" is selected in `Statement Period Length` using Alpine.js).

**Section 4: Advanced Options (Accordion Item)**
- **Title:** "Step 4: Optional Customizations"
- **Fields:**
    - `Preferred Supermarket Chain` (Select/Dropdown: Any, Coles, Woolworths, etc.)
    - `Preferred Petrol Station Chain` (Select/Dropdown: Any, BP, Shell, etc.)
    - `Include Quarterly Utilities` (Checkbox)

**Form Submission:**
- At the bottom of the form, include a primary button styled with DaisyUI (`btn-primary`): "**Generate Documents**".

**Right Column: Document Display Area**
- **Title:** "Generated Documents"
- This area will initially display an "empty state" message that guides the user, such as: "Fill out the form on the left and click 'Generate Documents' to see your mock bank statement and payslips appear here."
- After the user clicks "Generate Documents", this area will be populated with the results.
- **Layout:** Use a Tab component from DaisyUI.
    - **Tab 1:** "Bank Statement"
    - **Tab 2:** "Payslip 1"
    - **Tab 3:** "Payslip 2"
    - ...and so on for 5 payslips.
- **Content:** For now, you can populate the content of each tab with placeholder text representing the structure of a bank statement (e.g., a table with Date, Description, Debit, Credit, Balance columns) and a payslip.

**Interactivity with Alpine.js:**
- **State Management:** Use an `x-data` directive on a parent container to manage the form state.
- **Conditional Logic:**
    - Use `x-show` to toggle the visibility of the custom date pickers based on the "Statement Period Length" selection.
- **Form Submission:**
    - Use `@submit.prevent` on the form to handle the submission.
    - On submission, simulate an API call (e.g., using `setTimeout`). While the API call is in progress, the "Generate Documents" button should be disabled and show a loading spinner.
    - Upon successful generation, display a temporary success message (e.g., a DaisyUI `alert-success` toast notification) that says "Documents generated successfully!" before showing the results.
    - After the delay, update the Alpine.js state to show the document display area and populate the tabs with placeholder content.
    - If the backend returns validation errors, they must be displayed in red text directly below the corresponding form field that contains the error.

## 3. Code Examples, Data Structures & Constraints

**Tech Stack Summary:**
- **HTML:** Semantic HTML5
- **CSS Framework:** Tailwind CSS v3
- **UI Component Library:** DaisyUI
- **JavaScript Framework:** Alpine.js v3

**API Endpoints (for context, no actual implementation needed in the HTML):**
- `POST /auth/register`
- `POST /auth/login`
- `POST /profiles`
- `POST /profiles/{profileId}/generate`

**Constraints & What NOT to Do:**
- **DO NOT** write any backend code (Go, PHP, Node.js, etc.).
- **DO NOT** write any JavaScript outside of what is required for Alpine.js interactivity. No complex data processing logic.
- **DO NOT** use any other libraries or frameworks besides Tailwind CSS, DaisyUI, and Alpine.js, all included via CDN.
- **DO NOT** split the code into multiple files. Everything must be in a single `index.html`.
- **MUST** use the DaisyUI `collapse` component for the form sections.
- **MUST** implement the conditional logic for the custom date pickers using Alpine.js.
- **MUST** use a mobile-first, responsive design approach.
- **MUST** be fully accessible, adhering to WCAG 2.1 AA standards. This includes ensuring proper color contrast, full keyboard navigability, and clear focus indicators for all interactive elements.

## 4. Define a Strict Scope

You are only to create a single file: `index.html`. This file will contain the complete HTML structure, CDN links for all dependencies, and the necessary Alpine.js code for the described interactivity. No other files should be created or modified. The goal is a self-contained, static HTML file that demonstrates the complete user interface.

---
**Final Reminder:** This prompt is for generating the frontend scaffold. All AI-generated code will require careful human review, testing, and refinement to be considered production-ready.