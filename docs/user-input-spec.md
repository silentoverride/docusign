# User Input Fields and Validation Rules for Mock Financial Document Generator

This document outlines the detailed user input fields and their corresponding validation rules for the "Docusign - A tailored mock bank statement pdf generator" project. This information is crucial for the front-end user interface design and back-end data processing and validation.

## 1. Personal Information

*   **Field:** `Full Name`
    *   **Purpose:** To personalize the bank statement and payroll slips.
    *   **Data Type:** String
    *   **Validation:**
        *   Required.
        *   Minimum length: 3 characters.
        *   Maximum length: 100 characters.
        *   Only alphabetic characters, spaces, hyphens, and apostrophes allowed.
*   **Field:** `Residential Address`
    *   **Purpose:** To provide a realistic address on the documents and for location-based merchant generation (e.g., closest supermarket).
    *   **Data Type:** String
    *   **Validation:**
        *   Required.
        *   Minimum length: 10 characters.
        *   Maximum length: 200 characters.
        *   Should ideally be a valid Australian address format (e.g., "Unit 1, 123 Main St, Suburb, NSW 2000").
        *   Consider integration with an address validation API (future enhancement).
*   **Field:** `Email Address`
    *   **Purpose:** For account management and potentially sending generated documents.
    *   **Data Type:** String (Email format)
    *   **Validation:**
        *   Required.
        *   Must be a valid email format (e.g., `user@example.com`).
        *   Maximum length: 255 characters.
*   **Field:** `Phone Number`
    *   **Purpose:** For contact information on documents.
    *   **Data Type:** String (Numeric)
    *   **Validation:**
        *   Optional.
        *   If provided, must be a valid Australian phone number format (e.g., 10 digits, starting with 04 for mobile or 02/03/07/08 for landline).
        *   Example: `0412 345 678` or `(02) 1234 5678`.

## 2. Financial Profile Information

*   **Field:** `Employment Status`
    *   **Purpose:** To indicate the user's employment type, which might influence future transaction patterns or payroll slip details.
    *   **Data Type:** Enum/Dropdown
    *   **Validation:**
        *   Required.
        *   Allowed values: `Full-time`, `Part-time`, `Casual`.
*   **Field:** `Annual Gross Income`
    *   **Purpose:** To calculate net salary and influence transaction patterns.
    *   **Data Type:** Numeric (Decimal)
    *   **Validation:**
        *   Required.
        *   Must be a positive number.
        *   Minimum value: $20,000.00.
        *   Maximum value: $500,000.00.
        *   Allows up to 2 decimal places.
*   **Field:** `Payroll Frequency`
    *   **Purpose:** To determine the frequency of salary credits.
    *   **Data Type:** Enum/Dropdown
    *   **Validation:**
        *   Required.
        *   Allowed values: `Weekly`, `Fortnightly`, `Monthly`.
*   **Field:** `Payrun of Year`
    *   **Purpose:** To display the current payrun number within the financial year.
    *   **Data Type:** Integer
    *   **Validation:**
        *   Disabled (calculated field).
        *   Automatically calculated based on `Payroll Frequency` and the number of pay periods elapsed since the start of the current Australian financial year (July 1st).
*   **Payslip Earnings Section:**
    *   **Field:** `Earnings Description`
        *   **Purpose:** Description of the earnings type on the payslip.
        *   **Data Type:** String
        *   **Validation:**
            *   Default value: "Ordinary Hours".
            *   Editable.
            *   Minimum length: 3 characters.
            *   Maximum length: 100 characters.
    *   **Field:** `Hours`
        *   **Purpose:** Number of hours worked for the pay period.
        *   **Data Type:** Numeric (Decimal)
        *   **Validation:**
            *   Disabled (calculated field).
            *   Calculated based on `Payroll Frequency` for a standard 38-hour work week equivalent:
                *   Weekly: 38 hours
                *   Fortnightly: 76 hours
                *   Monthly: ~164.67 hours (38 hours/week * 52 weeks/year / 12 months/year)
            *   *Note: For part-time/casual employment, this field would typically be user-defined. For this mock generator, it's calculated based on the annual gross income and payroll frequency, implying a derived full-time equivalent.*
    *   **Field:** `Rate`
        *   **Purpose:** Hourly rate of pay.
        *   **Data Type:** Numeric (Decimal)
        *   **Validation:**
            *   Disabled (calculated field).
            *   Calculated as `Annual Gross Income` / 52 / 38.
    *   **Field:** `Pay Period Earnings`
        *   **Purpose:** Total gross earnings for the pay period.
        *   **Data Type:** Numeric (Decimal)
        *   **Validation:**
            *   Disabled (calculated field).
            *   Calculated as `Hours` * `Rate`.
    *   **UI Element:** `Add New Earnings Line Button`
        *   **Purpose:** Allows the user to add multiple custom earnings lines.
        *   **Functionality:** When clicked, adds a new set of `Earnings Description`, `Hours`, `Rate`, and `Pay Period Earnings` fields. The `Hours`, `Rate`, and `Pay Period Earnings` for these new lines would be editable.
    *   **Field:** `Total Earnings`
        *   **Purpose:** The sum of all `Pay Period Earnings` lines for the current pay period.
        *   **Data Type:** Numeric (Decimal)
        *   **Validation:**
            *   Disabled (calculated field).
            *   Calculated as the sum of all `Pay Period Earnings` fields.
    *   **Field:** `YTD Total Earnings`
        *   **Purpose:** Year-to-Date total gross earnings.
        *   **Data Type:** Numeric (Decimal)
        *   **Validation:**
            *   Disabled (calculated field).
            *   Calculated as `Total Earnings` * `Payrun of Year`.
*   **Payslip Deductions Section:**
    *   **Field:** `PAYG Tax Withheld`
        *   **Purpose:** The amount of Pay As You Go (PAYG) tax withheld for the pay period.
        *   **Data Type:** Numeric (Decimal)
        *   **Validation:**
            *   Disabled (calculated field).
            *   Calculated based on the 2024/2025 Australian Income Tax Rates and Medicare Levy Guideline, applied to the `Annual Gross Income` and adjusted for `Payroll Frequency`. This calculation will involve applying the relevant tax brackets and Medicare levy thresholds.
    *   **Field:** `YTD PAYG Tax Withheld`
        *   **Purpose:** Year-to-Date PAYG tax withheld.
        *   **Data Type:** Numeric (Decimal)
        *   **Validation:**
            *   Disabled (calculated field).
            *   Calculated as `PAYG Tax Withheld` * `Payrun of Year`.
    *   **Field:** `Other Deduction Description`
        *   **Purpose:** Description for an additional deduction (e.g., "Superannuation", "Health Insurance").
        *   **Data Type:** String
        *   **Validation:**
            *   Optional.
            *   Minimum length: 3 characters.
            *   Maximum length: 100 characters.
    *   **Field:** `Other Deduction Amount`
        *   **Purpose:** The amount for the additional deduction.
        *   **Data Type:** Numeric (Decimal)
        *   **Validation:**
            *   Optional.
            *   Must be a positive number.
            *   Allows up to 2 decimal places.
    *   **Field:** `YTD Other Deduction Amount`
        *   **Purpose:** Year-to-Date amount for this specific other deduction.
        *   **Data Type:** Numeric (Decimal)
        *   **Validation:**
            *   Disabled (calculated field).
            *   Calculated as `Other Deduction Amount` * `Payrun of Year`.
    *   **UI Element:** `Add New Other Deduction Line Button`
        *   **Purpose:** Allows the user to add multiple custom deduction lines.
        *   **Functionality:** When clicked, adds a new pair of `Other Deduction Description` and `Other Deduction Amount` fields, along with their corresponding `YTD Other Deduction Amount` field.
    *   **Field:** `Total Deductions`
        *   **Purpose:** The sum of all deduction amounts (PAYG + all "Other Deduction Amounts") for the current pay period.
        *   **Data Type:** Numeric (Decimal)
        *   **Validation:**
            *   Disabled (calculated field).
            *   Calculated as `PAYG Tax Withheld` + sum of all `Other Deduction Amount` fields.
*   **Payslip Reimbursements Section:**
    *   **Field:** `Reimbursement Description`
        *   **Purpose:** Description for a reimbursement (e.g., "Travel Expenses", "Office Supplies").
        *   **Data Type:** String
        *   **Validation:**
            *   Optional.
            *   Minimum length: 3 characters.
            *   Maximum length: 100 characters.
    *   **Field:** `Reimbursement Amount`
        *   **Purpose:** The amount for the reimbursement.
        *   **Data Type:** Numeric (Decimal)
        *   **Validation:**
            *   Optional.
            *   Must be a positive number.
            *   Allows up to 2 decimal places.
    *   **Field:** `YTD Reimbursement Amount`
        *   **Purpose:** Year-to-Date amount for this specific reimbursement.
        *   **Data Type:** Numeric (Decimal)
        *   **Validation:**
            *   Disabled (calculated field).
            *   Calculated as `Reimbursement Amount` * `Payrun of Year`.
    *   **UI Element:** `Add New Reimbursement Line Button`
        *   **Purpose:** Allows the user to add multiple custom reimbursement lines.
        *   **Functionality:** When clicked, adds a new pair of `Reimbursement Description` and `Reimbursement Amount` fields, along with their corresponding `YTD Reimbursement Amount` field.
    *   **Field:** `Total Reimbursements`
        *   **Purpose:** The sum of all `Reimbursement Amount` lines for the current pay period.
        *   **Data Type:** Numeric (Decimal)
        *   **Validation:**
            *   Disabled (calculated field).
            *   Calculated as the sum of all `Reimbursement Amount` fields.
*   **Payslip Superannuation Section:**
    *   **Field:** `Superannuation Fund Name`
        *   **Purpose:** The name of the superannuation fund.
        *   **Data Type:** String
        *   **Validation:**
            *   Optional.
            *   Minimum length: 3 characters.
            *   Maximum length: 100 characters.
    *   **Field:** `Superannuation Membership Number`
        *   **Purpose:** The user's membership number with the superannuation fund.
        *   **Data Type:** String
        *   **Validation:**
            *   Optional.
            *   Minimum length: 5 characters.
            *   Maximum length: 20 characters.
            *   Alphanumeric characters only.
    *   **Field:** `Superannuation Amount`
        *   **Purpose:** The superannuation contribution for the pay period.
        *   **Data Type:** Numeric (Decimal)
        *   **Validation:**
            *   Disabled (calculated field).
            *   Calculated as 11.5% of the `Pay Period Earnings` for the period.
    *   **Field:** `YTD Superannuation Amount`
        *   **Purpose:** Year-to-Date superannuation contributions.
        *   **Data Type:** Numeric (Decimal)
        *   **Validation:**
            *   Disabled (calculated field).
            *   Calculated as `Superannuation Amount` * `Payrun of Year`.
    *   **Field:** `Total Superannuation`
        *   **Purpose:** The sum of all superannuation contributions for the current pay period.
        *   **Data Type:** Numeric (Decimal)
        *   **Validation:**
            *   Disabled (calculated field).
            *   Calculated as the sum of all `Superannuation Amount` fields (if multiple super funds were allowed, though currently only one is specified).
*   **Payslip Annual Leave Section:**
    *   **Field:** `Annual Leave Description`
        *   **Purpose:** Description for annual leave.
        *   **Data Type:** String
        *   **Validation:**
            *   Default value: "Annual Leave".
            *   Editable.
            *   Minimum length: 3 characters.
            *   Maximum length: 100 characters.
    *   **Field:** `Hours Taken`
        *   **Purpose:** Number of annual leave hours taken in the pay period.
        *   **Data Type:** Numeric (Decimal)
        *   **Validation:**
            *   Optional.
            *   Must be a non-negative number.
            *   Allows up to 2 decimal places.
    *   **Field:** `Annual Leave Rate`
        *   **Purpose:** Hourly rate for annual leave.
        *   **Data Type:** Numeric (Decimal)
        *   **Validation:**
            *   Disabled (calculated field).
            *   Calculated as the `Rate` from the Payslip Earnings Section.
    *   **Field:** `Annual Leave Total`
        *   **Purpose:** Total amount for annual leave taken.
        *   **Data Type:** Numeric (Decimal)
        *   **Validation:**
            *   Disabled (calculated field).
            *   Calculated as `Hours Taken` * `Annual Leave Rate`.
    *   **Field:** `Annual Leave Hours Accrued`
        *   **Purpose:** Annual leave hours accrued in the pay period.
        *   **Data Type:** Numeric (Decimal)
        *   **Validation:**
            *   Disabled (calculated field).
            *   Calculated based on `Payroll Frequency`:
                *   Weekly: 2.88 hours
                *   Fortnightly: 5.76 hours
                *   Monthly: 12.48 hours
    *   **Field:** `Total Annual Leave Accrued`
        *   **Purpose:** Year-to-Date annual leave hours accrued.
        *   **Data Type:** Numeric (Decimal)
        *   **Validation:**
            *   Disabled (calculated field).
            *   Calculated as `Annual Leave Hours Accrued` * `Payrun of Year`.
*   **Payslip Sick Leave Section:**
    *   **Field:** `Sick Leave Description`
        *   **Purpose:** Description for sick leave.
        *   **Data Type:** String
        *   **Validation:**
            *   Default value: "Sick Leave".
            *   Editable.
            *   Minimum length: 3 characters.
            *   Maximum length: 100 characters.
    *   **Field:** `Hours Taken`
        *   **Purpose:** Number of sick leave hours taken in the pay period.
        *   **Data Type:** Numeric (Decimal)
        *   **Validation:**
            *   Optional.
            *   Must be a non-negative number.
            *   Allows up to 2 decimal places.
    *   **Field:** `Sick Leave Rate`
        *   **Purpose:** Hourly rate for sick leave.
        *   **Data Type:** Numeric (Decimal)
        *   **Validation:**
            *   Disabled (calculated field).
            *   Calculated as the `Rate` from the Payslip Earnings Section.
    *   **Field:** `Sick Leave Total`
        *   **Purpose:** Total amount for sick leave taken.
        *   **Data Type:** Numeric (Decimal)
        *   **Validation:**
            *   Disabled (calculated field).
            *   Calculated as `Hours Taken` * `Sick Leave Rate`.
    *   **Field:** `Sick Leave Hours Accrued`
        *   **Purpose:** Sick leave hours accrued in the pay period.
        *   **Data Type:** Numeric (Decimal)
        *   **Validation:**
            *   Disabled (calculated field).
            *   Calculated based on `Payroll Frequency`:
                *   Weekly: 1.43 hours
                *   Fortnightly: 2.86 hours
                *   Monthly: 6.19 hours
    *   **Field:** `Total Sick Leave Accrued`
        *   **Purpose:** Year-to-Date sick leave hours accrued.
        *   **Data Type:** Numeric (Decimal)
        *   **Validation:**
            *   Disabled (calculated field).
            *   Calculated as `Sick Leave Hours Accrued` * `Payrun of Year`.
*   **Field:** `Employer Name`
    *   **Purpose:** To appear in salary credit descriptions and payroll slips.
    *   **Data Type:** String
    *   **Validation:**
        *   Required.
        *   Minimum length: 3 characters.
        *   Maximum length: 100 characters.
        *   Only alphanumeric characters, spaces, and common punctuation (e.g., comma, period, hyphen) allowed.
*   **Field:** `Employer Address`
    *   **Purpose:** To appear on payroll slips.
    *   **Data Type:** String
    *   **Validation:**
        *   Required.
        *   Minimum length: 10 characters.
        *   Maximum length: 200 characters.
        *   Should ideally be a valid Australian address format.
*   **Field:** `Employer ABN` (Australian Business Number)
    *   **Purpose:** To appear on payroll slips for authenticity.
    *   **Data Type:** String (Numeric)
    *   **Validation:**
        *   Required.
        *   Must be exactly 11 digits.
        *   Format: `XX XXX XXX XXX`.
*   **Field:** `Employer ACN` (Australian Company Number)
    *   **Purpose:** To appear on payroll slips for authenticity.
    *   **Data Type:** String (Numeric)
    *   **Validation:**
        *   Optional.
        *   If provided, must be exactly 9 digits.
        *   Format: `XXX XXX XXX`.
*   **Field:** `Employer Phone Number`
    *   **Purpose:** To appear on payroll slips.
    *   **Data Type:** String (Numeric)
    *   **Validation:**
        *   Optional.
        *   If provided, must be a valid Australian phone number format.
*   **Field:** `Employer Email Address`
    *   **Purpose:** To appear on payroll slips.
    *   **Data Type:** String (Email format)
    *   **Validation:**
        *   Optional.
        *   If provided, must be a valid email format.
        *   Maximum length: 255 characters.
*   **Field:** `Initial Account Balance`
    *   **Purpose:** The starting balance for the bank statement.
    *   **Data Type:** Numeric (Decimal)
    *   **Validation:**
        *   Required.
        *   Can be positive or negative.
        *   Minimum value: -$10,000.00.
        *   Maximum value: $100,000.00.
        *   Allows up to 2 decimal places.
*   **Field:** `Account BSB`
    *   **Purpose:** To display on the bank statement.
    *   **Data Type:** String (Numeric)
    *   **Validation:**
        *   Required.
        *   Must be exactly 6 digits.
        *   Format: `XXX-XXX` (e.g., `082-465`).
*   **Field:** `Account Number`
    *   **Purpose:** To display on the bank statement.
    *   **Data Type:** String (Numeric)
    *   **Validation:**
        *   Required.
        *   Minimum length: 6 digits.
        *   Maximum length: 10 digits.
        *   Format: `XXXXXXXXXX` (e.g., `32-348-4046`).
*   **Field:** `Account Name`
    *   **Purpose:** To display on the bank statement (e.g., "Everyday Account", "Savings Account").
    *   **Data Type:** String
    *   **Validation:**
        *   Required.
        *   Minimum length: 3 characters.
        *   Maximum length: 50 characters.
        *   Only alphanumeric characters and spaces allowed.
*   **Field:** `Savings Frequency`
    *   **Purpose:** To determine the frequency of transfers to savings.
    *   **Data Type:** Enum/Dropdown
    *   **Validation:**
        *   Optional.
        *   Allowed values: `Same as Payroll`, `Weekly`, `Fortnightly`, `Monthly`, `None`.
        *   Default: `Same as Payroll`.

## 3. Statement Period

*   **Field:** `Statement Issue Date`
    *   **Purpose:** The date the statement is generated/issued.
    *   **Data Type:** Date
    *   **Validation:**
        *   Required.
        *   Defaults to the current date of generation.
        *   Must be a valid date format (e.g., `DD/MM/YYYY`).
        *   Cannot be in the future.
*   **Field:** `Statement Period Length`
    *   **Purpose:** To allow users to select predefined statement date ranges.
    *   **Data Type:** Enum/Dropdown
    *   **Validation:**
        *   Required.
        *   Allowed values: `1 Month`, `3 Months`, `6 Months`, `12 Months`, `Current Financial Year`, `Prior Financial Year`, `Custom`.
        *   Default: `1 Month`.
*   **Field:** `Statement Start Date`
    *   **Purpose:** Defines the beginning of the transaction period. Only editable if `Statement Period Length` is `Custom`.
    *   **Data Type:** Date
    *   **Validation:**
        *   Required if `Statement Period Length` is `Custom`.
        *   Must be a valid date format (e.g., `DD/MM/YYYY`).
        *   Cannot be in the future.
        *   Must be before `Statement End Date`.
*   **Field:** `Statement End Date`
    *   **Purpose:** Defines the end of the transaction period. Only editable if `Statement Period Length` is `Custom`.
    *   **Data Type:** Date
    *   **Validation:**
        *   Required if `Statement Period Length` is `Custom`.
        *   Must be a valid date format (e.g., `DD/MM/YYYY`).
        *   Cannot be in the future.
        *   Must be after `Statement Start Date`.

## 4. Optional Transaction Customization (Advanced Inputs)

*   **Field:** `Preferred Supermarket Chain`
    *   **Purpose:** To influence the supermarket transactions generated.
    *   **Data Type:** Enum/Dropdown
    *   **Validation:**
        *   Optional.
        *   Allowed values: `Any (Random)`, `Coles`, `Woolworths`, `Aldi`, `Harris Farm`, `IGA`.
        *   Default: `Any (Random)`.
*   **Field:** `Preferred Petrol Station Chain`
    *   **Purpose:** To influence the petrol transactions generated.
    *   **Data Type:** Enum/Dropdown
    *   **Validation:**
        *   Optional.
        *   Allowed values: `Any (Random)`, `BP Connect`, `Shell`, `Metro Petroleum`.
        *   Default: `Any (Random)`.
*   **Field:** `Preferred Telco Provider`
    *   **Purpose:** To influence the telco bill description.
    *   **Data Type:** Enum/Dropdown
    *   **Validation:**
        *   Optional.
        *   Allowed values: `Any (Random)`, `Telstra`, `Optus`, `Vodafone`.
        *   Default: `Any (Random)`.
*   **Field:** `Preferred Insurance Provider`
    *   **Purpose:** To influence the insurance premium description.
    *   **Data Type:** Enum/Dropdown
    *   **Validation:**
        *   Optional.
        *   Allowed values: `Any (Random)`, `Medibank`, `NIB`, `AHM`, `BUPA`, `HCF`.
        *   Default: `Any (Random)`.
*   **Field:** `Include Quarterly Utilities`
    *   **Purpose:** To allow users to opt-in/out of quarterly utility bills.
    *   **Data Type:** Boolean (Checkbox)
    *   **Validation:**
        *   Optional.
        *   Default: `True`.