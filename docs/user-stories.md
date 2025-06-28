# User Stories

This document contains the user stories for the Mock Financial Document Generator project.

---

### **Epic: User Account Management**

**User Story 1: User Registration**

*   **As a** new user,
*   **I want** to be able to create a new account using my email and a password,
*   **So that** I can securely access the application and save my generated profiles.

**Acceptance Criteria:**

*   Given I am on the registration page,
*   When I enter a valid email address and a password that meets the security criteria,
*   And I click the "Register" button,
*   Then my account is created, and I am automatically logged in.

**User Story 2: User Login**

*   **As a** registered user,
*   **I want** to be able to log in with my email and password,
*   **So that** I can access my dashboard and previously created financial profiles.

**Acceptance Criteria:**

*   **Scenario: Successful Login**
    *   Given I am on the login page,
    *   When I enter my correct email and password,
    *   And I click the "Login" button,
    *   Then I am successfully authenticated and redirected to my dashboard.

*   **Scenario: Invalid Credentials**
    *   Given I am on the login page,
    *   When I enter an incorrect email or password,
    *   And I click the "Login" button,
    *   Then I see an error message stating "Invalid username or password."

*   **Scenario: Empty Credentials**
    *   Given I am on the login page,
    *   When I leave the email or password field blank,
    *   And I click the "Login" button,
    *   Then I see an error message indicating that both fields are required.

*   **Scenario: User Logout**
    *   Given I am logged into the application,
    *   When I click the "Logout" button,
    *   Then my session is terminated, and I am redirected to the login page.

---

### **Epic: Financial Profile Creation**

**User Story 3: Input Personal and Financial Data**

*   **As a** user,
*   **I want** to be able to enter my personal, financial, and employment details into a clear and structured form,
*   **So that** the system can use this information to generate a realistic and personalized financial profile.

**Acceptance Criteria:**

*   Given I am creating a new financial profile,
*   When I access the data input form,
*   Then I see all the fields specified in the `user-input-spec.md` document.
*   And the form provides clear validation feedback for each field.

---

### **Epic: Document Generation and Handling**

**User Story 4: Generate Bank Statement and Payslips**

*   **As a** user,
*   **I want** to be able to click a button to generate a full set of financial documents based on the data I provided,
*   **So that** I can receive a mock bank statement and five corresponding payslips.

**Acceptance Criteria:**

*   Given I have filled out all the required information in the profile form,
*   When I click the "Generate Documents" button,
*   Then the system processes the data and generates a bank statement and five payslips according to the rules in `transactionRules.md`.

**User Story 5: View Generated Documents Online**

*   **As a** user,
*   **I want** to be able to preview the generated bank statement and payslips directly within the web application,
*   **So that** I can verify their accuracy and appearance before downloading.

**Acceptance Criteria:**

*   Given that the documents have been successfully generated,
*   When I navigate to the results page,
*   Then I can view the full bank statement and each of the five payslips in a clean, readable format.

**User Story 6: Download Documents as PDF**

*   **As a** user,
*   **I want** to be able to download the complete set of generated documents as a single, bundled PDF file,
*   **So that** I can easily save, share, or use them for my testing or simulation purposes.

**Acceptance Criteria:**

*   Given I am viewing the generated documents,
*   When I click the "Download PDF" button,
*   Then the system generates a PDF file containing the bank statement and all five payslips.
*   And the PDF is downloaded to my computer.