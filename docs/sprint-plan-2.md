# Sprint Plan: Sprint 2

**Sprint Duration:** 2 Weeks

---

## 1. Sprint Goal

The primary goal of Sprint 2 is to implement the core document generation and delivery features of the application. This includes generating bank statements and payslips based on user-provided data, allowing users to preview these documents online, and enabling them to download the documents as a single PDF file.

---

## 2. Selected User Stories

The following user stories have been selected from the product backlog for this sprint:

*   **User Story 4: Generate Bank Statement and Payslips**
    *   **Description:** As a user, I want to be able to click a button to generate a full set of financial documents based on the data I provided, so that I can receive a mock bank statement and five corresponding payslips.
*   **User Story 5: View Generated Documents Online**
    *   **Description:** As a user, I want to be able to preview the generated bank statement and payslips directly within the web application, so that I can verify their accuracy and appearance before downloading.
*   **User Story 6: Download Documents as PDF**
    *   **Description:** As a user, I want to be able to download the complete set of generated documents as a single, bundled PDF file, so that I can easily save, share, or use them for my testing or simulation purposes.
*   **Feature: Advanced Transaction Customization**
    *   **Description:** Allow users to select preferred vendors for categories like supermarkets, petrol stations, and telco providers to further personalize the generated statements.

---

## 3. Task Breakdown

### User Story 4: Generate Bank Statement and Payslips

*   **Task 4.1:** Design the backend logic for generating transactions based on the rules defined in `transactionRules.md`.
*   **Task 4.2:** Implement the Go service to generate realistic bank statement data, including transaction dates, descriptions, and amounts.
*   **Task 4.3:** Implement the Go service to generate data for five corresponding payslips.
*   **Task 4.4:** Create the backend API endpoint that receives a request and triggers the document generation process.
*   **Task 4.5:** Write unit tests for the transaction and payslip generation logic to ensure accuracy.

### User Story 5: View Generated Documents Online

*   **Task 5.1:** Design the UI for the document preview page, ensuring it is clean and easy to read.
*   **Task 5.2:** Implement the frontend of the preview page using Templ templates to render the bank statement and payslips.
*   **Task 5.3:** Create the backend API endpoint to fetch the generated document data for display on the frontend.
*   **Task 5.4:** Write integration tests to verify that the generated data is correctly displayed on the preview page.

### User Story 6: Download Documents as PDF

*   **Task 6.1:** Research and select a suitable Go library for generating PDF documents from HTML or structured data.
*   **Task 6.2:** Implement a PDF generation service that takes the bank statement and payslip data and compiles it into a single PDF file.
*   **Task 6.3:** Create the backend API endpoint to handle the PDF download request.
*   **Task 6.4:** Add a "Download PDF" button to the document preview page.
*   **Task 6.5:** Write tests for the PDF generation service to ensure the output is well-formatted and correct.

### Feature: Advanced Transaction Customization

*   **Task 7.1:** Design the UI for selecting preferred vendors for different spending categories.
*   **Task 7.2:** Implement the frontend component to allow users to select vendors.
*   **Task 7.3:** Update the backend transaction generation logic to incorporate the user's vendor preferences.
*   **Task 7.4:** Write unit tests to verify that the vendor customization is correctly applied to the generated transactions.

---

## 4. Sprint Review & Retrospective

At the end of the sprint, the team will conduct a sprint review to demonstrate the completed document generation and download functionality. A retrospective will follow to discuss the sprint and identify areas for improvement.