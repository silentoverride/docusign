# Transaction Service Internal Logic

This document outlines the detailed internal logic for the `Transaction Service`. It provides a blueprint for implementing the transaction generation engine in Go.

## 1. Service Overview

The `Transaction Service` is responsible for generating a realistic list of financial transactions based on a user's financial profile.

*   **Input:** A `FinancialProfile` object (as defined in `database-schema.md`).
*   **Output:** A sorted list of `Transaction` objects and a list of `Payslip` objects.

## 2. Core Data Structures (Go)

```go
package transactions

import "time"

type FinancialProfile struct {
    // Fields corresponding to the financial_profiles table
    // e.g., FullName, AnnualGrossIncome, PayrollFrequency, etc.
}

type Transaction struct {
    Date        time.Time
    Description string
    Amount      float64 // Negative for debits, positive for credits
    Balance     float64
    Category    string
}

type Payslip struct {
    PayPeriodStartDate time.Time
    PayPeriodEndDate   time.Time
    GrossEarnings      float64
    TaxWithheld        float64
    NetPay             float64
    // ... other payslip fields from user-input-spec.md
}

type GenerationContext struct {
    Profile            *FinancialProfile
    StartDate          time.Time
    EndDate            time.Time
    Transactions       []*Transaction
    InitialBalance     float64
    // ... other context-specific data like pre-calculated variances
}
```

## 3. High-Level Logic Flow

1.  **Initialization:**
    *   Receive the `FinancialProfile`.
    *   Create a `GenerationContext` for the statement period.
    *   Calculate and store statement-wide variables (e.g., rent variance, savings percentage).
    *   Initialize an empty slice for `transactions`.

2.  **Generate Transaction Sets:**
    *   Iterate through each day from the `StartDate` to the `EndDate`.
    *   For each day, call a series of generator functions, each responsible for a specific transaction category (e.g., `generateIncome`, `generateDailyCoffee`, `generateRent`).
    *   Each generator function checks if a transaction should occur on the current day based on its rules (frequency, day of the week, probability).
    *   If a transaction is generated, it is appended to the `transactions` slice.

3.  **Finalization:**
    *   **Sort Transactions:** Sort the `transactions` slice chronologically. For transactions on the same day, maintain a consistent order.
    *   **Calculate Running Balance:** Iterate through the sorted transactions, calculating the `Balance` after each entry, starting from the `InitialBalance`.
    *   **Generate Payslips:** Based on the generated income transactions, create the corresponding `Payslip` objects.
    *   **Return:** Return the final list of `Transaction` and `Payslip` objects.

## 4. Transaction Generator Logic (Pseudocode)

This section provides pseudocode for each transaction category, translating the rules from `transactionRules.md`.

### 4.1. Income Generator

```
function generateIncome(context, currentDate):
  if isPayday(currentDate, context.Profile.PayrollFrequency):
    netSalary = calculateNetSalary(context.Profile.AnnualGrossIncome, context.Profile.PayrollFrequency)
    createTransaction(
      date: currentDate,
      description: "SALARY CREDIT " + context.Profile.EmployerName.toUpperCase(),
      amount: netSalary,
      category: "Income"
    )
```

### 4.2. Savings Generator

```
function generateSavings(context, currentDate):
  if isPayday(currentDate, context.Profile.PayrollFrequency):
    netSalary = getSalaryForPeriod(currentDate)
    savingsAmount = calculateSavingsAmount(netSalary, context.StatementSavingsVariance)
    createTransaction(
      date: currentDate,
      description: "ONLINE TRANSFER TO SAVER",
      amount: -savingsAmount,
      category: "Savings"
    )
```

### 4.3. Fixed Debits Generator (Example: Rent)

```
function generateRent(context, currentDate):
  if currentDate.Weekday() == Monday:
    rentAmount = calculateVariedAmount(680.00, context.StatementRentVariance)
    createTransaction(
      date: currentDate,
      description: "INTERNET BPAY " + formatDate(currentDate) + " DEFT RENT",
      amount: -rentAmount,
      category: "Rent"
    )
```

### 4.4. Variable Expenses Generator (Example: Daily Coffee)

```
function generateDailyCoffee(context, currentDate):
  if isWeekday(currentDate):
    coffeeAmount = calculateVariedAmount(5.80, context.StatementCoffeeVariance)
    merchantName, suburb = getMerchantFromGooglePlaces("cafe", context.Profile.ResidentialAddress)
    transactionRef = createCardTransactionRef(merchantName, currentDate)
    createTransaction(
      date: currentDate,
      description: "[CARD4] " + formatDate(currentDate) + " POS WDL " + merchantName + " " + suburb + " " + transactionRef,
      amount: -coffeeAmount,
      category: "Food & Drink"
    )
```

### 4.5. Probabilistic Expenses Generator (Example: Meals Out)

```
function generateMealsOut(context, currentDate):
  if (currentDate.Weekday() == Wednesday or currentDate.Weekday() == Friday):
    if shouldOccur(70%): // Check against probability
      mealAmount = random(20.00, 75.00)
      // ... fetch merchant, create description ...
      createTransaction(...)
```

## 5. Google Places API Integration

*   The service will have a dedicated client for interacting with the Google Places API.
*   This client will be responsible for:
    *   Making API requests (e.g., Text Search, Nearby Search).
    *   Handling API key management securely.
    *   Implementing a fallback mechanism (e.g., using a predefined list of generic merchants) if the API fails or is disabled.
*   To manage costs, an in-memory cache (e.g., using a map with a TTL) should be implemented to store API results for a short period.
```

This detailed design provides a clear path for the development team to implement the `Transaction Service` accurately and efficiently.