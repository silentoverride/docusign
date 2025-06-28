# Data Dictionary

This document provides a detailed description of the data elements used in the Mock Financial Document Generator application. It is based on the `user-input-spec.md` and is intended to be a technical reference for the development team.

---

## 1. Personal Information

| Field Name | Data Type | Format / Example | Validation Rules | Notes |
| :--- | :--- | :--- | :--- | :--- |
| `fullName` | String | "John Doe" | Required, 3-100 chars, alpha, space, hyphen, apostrophe | Used for personalizing documents. |
| `residentialAddress` | String | "Unit 1, 123 Main St, Suburb, NSW 2000" | Required, 10-200 chars | Used for location-based transactions. |
| `emailAddress` | String | "user@example.com" | Required, valid email format, max 255 chars | Used for account management. |
| `phoneNumber` | String | "0412345678" | Optional, valid Australian format | Contact information on documents. |

---

## 2. Financial Profile Information

| Field Name | Data Type | Format / Example | Validation Rules | Notes |
| :--- | :--- | :--- | :--- | :--- |
| `employmentStatus` | Enum | "Full-time" | Required, one of: `Full-time`, `Part-time`, `Casual` | Influences transaction patterns. |
| `annualGrossIncome` | Decimal | 85000.00 | Required, positive, 20000-500000, 2 decimal places | Used to calculate salary and taxes. |
| `payrollFrequency` | Enum | "Weekly" | Required, one of: `Weekly`, `Fortnightly`, `Monthly` | Determines salary credit frequency. |
| `employerName` | String | "Example Corp" | Required, 3-100 chars, alphanumeric, space, punctuation | Appears on payslips and in transactions. |
| `employerAddress` | String | "456 Business Rd, Cityville, NSW 2000" | Required, 10-200 chars | Appears on payslips. |
| `employerABN` | String | "12345678901" | Required, 11 digits | Australian Business Number. |
| `employerACN` | String | "123456789" | Optional, 9 digits | Australian Company Number. |
| `initialAccountBalance` | Decimal | 5000.00 | Required, -10000 to 100000, 2 decimal places | Starting balance for the bank statement. |
| `accountBSB` | String | "082-465" | Required, 6 digits, `XXX-XXX` format | Bank-State-Branch number. |
| `accountNumber` | String | "123456789" | Required, 6-10 digits | Bank account number. |
| `accountName` | String | "Everyday Account" | Required, 3-50 chars, alphanumeric, space | Name of the bank account. |

---

## 3. Statement Period

| Field Name | Data Type | Format / Example | Validation Rules | Notes |
| :--- | :--- | :--- | :--- | :--- |
| `statementIssueDate` | Date | "2025-06-28" | Required, `YYYY-MM-DD`, not in future | The date the statement is generated. |
| `statementPeriodLength` | Enum | "1 Month" | Required, one of predefined values | Defines the duration of the statement. |
| `statementStartDate` | Date | "2025-05-28" | Required if `statementPeriodLength` is `Custom` | Start of the transaction period. |
| `statementEndDate` | Date | "2025-06-28" | Required if `statementPeriodLength` is `Custom` | End of the transaction period. |

---

## 4. Optional Transaction Customization

| Field Name | Data Type | Format / Example | Validation Rules | Notes |
| :--- | :--- | :--- | :--- | :--- |
| `preferredSupermarket` | Enum | "Coles" | Optional, one of predefined values | Influences supermarket transaction generation. |
| `preferredPetrolStation` | Enum | "BP Connect" | Optional, one of predefined values | Influences petrol transaction generation. |
| `preferredTelco` | Enum | "Telstra" | Optional, one of predefined values | Influences telco bill description. |
| `preferredInsurance` | Enum | "Medibank" | Optional, one of predefined values | Influences insurance premium description. |
| `includeQuarterlyUtilities` | Boolean | true | Optional, `true` or `false` | Determines if quarterly bills are included. |