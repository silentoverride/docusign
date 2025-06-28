# Transaction Service: Detailed Design

## 1. Overview

This document provides a detailed design for the `Transaction Service`. This service is the core business logic engine of the Mock Financial Document Generator. Its sole responsibility is to take a `FinancialProfile` as input and generate a realistic list of `Transaction` objects based on a configurable set of rules. The service is designed to be stateless, deterministic (for a given profile and rule set), and highly configurable.

## 2. Core Data Structures (Go)

The following Go structs will be used within the service.

```go
package transaction

import "time"

// Transaction represents a single financial transaction.
type Transaction struct {
	Date        time.Time `json:"date"`
	Description string    `json:"description"`
	Amount      float64   `json:"amount"` // Negative for debits, positive for credits
	Balance     float64   `json:"balance"`
	Merchant    Merchant  `json:"merchant"`
	Type        string    `json:"type"` // e.g., "income", "utility", "spending"
}

// Merchant holds details about the transaction merchant.
type Merchant struct {
	Name    string `json:"name"`
	City    string `json:"city"`
	Country string `json:"country"`
	ID      string `json:"id"` // Unique internal merchant ID
}

// FinancialProfile is the input to the service.
// This is a simplified version based on transactionRules.md.
type FinancialProfile struct {
	UserID           string    `json:"userId"`
	AnnualIncome     int       `json:"annualIncome"`
	PayrollFrequency string    `json:"payrollFrequency"` // "Weekly", "Fortnightly", "Monthly"
	EmployerName     string    `json:"employerName"`
	StatementStart   time.Time `json:"statementStart"`
	StatementEnd     time.Time `json:"statementEnd"`
	HomeAddress      string    `json:"homeAddress"` // For location-based lookups
}
```

## 3. Rule Configuration (`rules.yaml`)

The entire transaction generation logic will be driven by a `rules.yaml` file. This allows for easy modification of the simulation without changing Go code. The file will be parsed into a struct that mirrors the YAML structure.

### 3.1. Top-Level Structure

```yaml
# rules.yaml
incomeRules:
  # ...
fixedRules:
  # ...
probabilisticRules:
  # ...
```

### 3.2. Rule Type Definitions

#### Income Rules
Handles salary payments.

```yaml
# rules.yaml
incomeRules:
  - ruleName: "Salary Credit"
    descriptionTemplate: "SALARY CREDIT {{.EmployerName}}"
    # Australian ATO marginal tax brackets. The Go implementation will calculate the total annual tax
    # based on these tiers to determine the net income per pay period.
    # The formula for a given income is: Tax = baseTax + ((income - (threshold - 1)) * rate)
    taxBrackets:
      - threshold: 190001
        baseTax: 51638
        rate: 0.45
      - threshold: 135001
        baseTax: 31288
        rate: 0.37
      - threshold: 45001
        baseTax: 4288
        rate: 0.30
      - threshold: 18201
        baseTax: 0
        rate: 0.16
      - threshold: 0
        baseTax: 0
        rate: 0.00
```

#### Fixed-Frequency Rules
For transactions that occur on specific, predictable schedules.

```yaml
# rules.yaml
fixedRules:
  - ruleName: "Rent Payment"
    descriptionTemplate: "INTERNET BPAY {{.Date.Format \"02/01\"}} DEFT RENT"
    amount: -680.00
    variance: 0.15 # +/- 15%
    frequency: "Weekly" # "Weekly", "Monthly", "Quarterly"
    dayOfWeek: "Monday" # For Weekly
    dayOfMonth: 1 # For Monthly/Quarterly

  - ruleName: "Netflix Subscription"
    descriptionTemplate: "{{.Card4}} {{.Date.Format \"02/01\"}} NETFLIX.COM/BILL {{.CardTransactionRef}}"
    amount: -25.99
    variance: 0.0 # No variance
    frequency: "Monthly"
    dayOfMonth: 5
```

#### Probabilistic Rules
For transactions that have a chance of occurring on any given day.

```yaml
# rules.yaml
probabilisticRules:
  - ruleName: "Meals Out / Food Delivery"
    descriptionTemplate: "{{.Card4}} {{.Date.Format \"02/01\"}} POS WDL {{.Merchant.Name}} {{.Merchant.City}} {{.CardTransactionRef}}"
    minAmount: -75.00
    maxAmount: -20.00
    # Occurs on these days with the specified probability
    schedule:
      - day: "Wednesday"
        probability: 0.7
      - day: "Friday"
        probability: 0.7
    # Google Places API query to find merchants
    merchantQuery: "restaurant"

  - ruleName: "Fast Food"
    descriptionTemplate: "{{.Card4}} {{.Date.Format \"02/01\"}} POS WDL {{.Merchant.Name}} {{.Merchant.City}} {{.CardTransactionRef}}"
    minAmount: -25.00
    maxAmount: -11.00
    # Applies to all days
    schedule:
      - day: "Any"
        probability: 0.25
    merchantQuery: "fast food"
    # Specific merchant names to choose from
    merchantNames: ["MCDONALD'S", "KFC", "HUNGRY JACK'S"]
```

## 4. Internal Components & Logic

### 4.1. Rule Engine

The engine will consist of a set of processors, each responsible for a specific rule type.

```go
package transaction

// RuleProcessor defines the interface for any rule type.
// It checks if a transaction should be generated for a given day.
type RuleProcessor interface {
    Process(profile FinancialProfile, date time.Time, config interface{}) ([]Transaction, error)
}

// FixedRuleProcessor handles fixed-frequency events.
type FixedRuleProcessor struct { /* dependencies */ }
func (p *FixedRuleProcessor) Process(...) ([]Transaction, error) {
    // Logic to check if date matches the rule's frequency (e.g., is it the 5th of the month?)
}

// ProbabilisticRuleProcessor handles chance-based events.
type ProbabilisticRuleProcessor struct { /* dependencies */ }
func (p *ProbabilisticRuleProcessor) Process(...) ([]Transaction, error) {
    // Logic to check if the day matches the schedule and then roll the dice (rand.Float64() < probability)
}
```

### 4.2. Transaction Generator (Orchestrator)

This is the main component that drives the process.

```go
package transaction

type Generator struct {
    RuleProcessors map[string]RuleProcessor
    RuleConfig     *Config // Parsed rules.yaml
    MerchantSvc    MerchantService
}

func (g *Generator) Generate(profile FinancialProfile) ([]Transaction, error) {
    var transactions []Transaction
    
    // Iterate through each day in the statement period
    for date := profile.StatementStart; date.Before(profile.StatementEnd.AddDate(0, 0, 1)); date = date.AddDate(0, 0, 1) {
        
        // 1. Process Income Rules
        // ...
        
        // 2. Process Fixed Rules
        // ...
        
        // 3. Process Probabilistic Rules
        // ...
    }
    
    // 4. Sort all generated transactions by date
    // ...
    
    // 5. Calculate running balance
    // ...
    
    return transactions, nil
}
```

### 4.3. Merchant Service

This service abstracts the interaction with the Google Places API and provides caching.

```go
package transaction

type MerchantService interface {
    FindMerchant(query, locationHint string) (Merchant, error)
}

type GooglePlacesMerchantService struct {
    APIKey string
    Cache  *SomeCache // e.g., go-cache
}

func (s *GooglePlacesMerchantService) FindMerchant(...) (Merchant, error) {
    // 1. Check cache first
    // 2. If not in cache, call Google Places API
    // 3. Populate cache with result
    // 4. Return merchant
}
```

## 5. High-Level Data Flow

1.  An HTTP request hits the `Generate Document` endpoint.
2.  The handler calls the `TransactionService.Generate(profile)` method.
3.  The `Generator` iterates from `StatementStart` to `StatementEnd`.
4.  For each day, it invokes the appropriate `RuleProcessor` for each rule defined in `rules.yaml`.
5.  If a rule's conditions are met:
    *   A `Transaction` object is created.
    *   Amounts are calculated, applying any variance.
    *   If a `merchantQuery` is present, the `MerchantService` is called to fetch realistic merchant data.
    *   The description is formatted using the `descriptionTemplate`.
    *   The new transaction is added to a list.
6.  After the loop finishes, the complete list of transactions is sorted by date.
7.  A final pass calculates the `Balance` for each transaction.
8.  The final list of transactions is returned to the handler.

This detailed design provides a clear and robust plan for building the Transaction Service, separating the core logic from the configurable rule parameters.