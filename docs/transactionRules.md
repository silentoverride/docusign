# Transaction Rules
```javascript
const merchantTypes = [
  'parking',
  'gas_station',
  'grocery_store',
  'restaurant',
  'atm',
  'pharmacy',
  'retail_store',
  'entertainment',
  'public_transport',
  'insurance',
  'online_shopping'
];

// Generate an array of all possible 3-digit codes from 100 to 999
function generateCodePool() {
  const codes = [];
  for (let i = 100; i <= 999; i++) {
    codes.push(i);
  }
  return codes;
}

// Fisher-Yates shuffle
function shuffle(array) {
  let currentIndex = array.length, randomIndex;

  while (currentIndex !== 0) {
    randomIndex = Math.floor(Math.random() * currentIndex);
    currentIndex--;

    // Swap
    [array[currentIndex], array[randomIndex]] = [array[randomIndex], array[currentIndex]];
  }
  return array;
}

// Assign random unique codes to merchant types
function assignRandomCodes(types) {
  const pool = generateCodePool();
  shuffle(pool);

  const typeCodes = {};
  types.forEach((type, index) => {
    typeCodes[type] = String(pool[index]);
  });

  return typeCodes;
}

function generateMerchantID(merchantType, typeCodes) {
  const prefix = '74';
  const group = typeCodes[merchantType];
  const store = String(Math.floor(Math.random() * 900) + 100);
  return `${prefix}${group}${store}`;
}

function getRandomItem(arr) {
  return arr[Math.floor(Math.random() * arr.length)];
}

// Your merchantType keyword mapping and merchant list omitted for brevity
// Reuse the inferMerchantType() function and merchantTypeKeywords map from previous example

const merchantTypeKeywords = {
  'coffee|cafe|bar': 'restaurant',
  'gym|fitness': 'entertainment',
  'clothing|deparment|book': 'retail_store',
  'ride|transport': 'public_transport',
  'market|grocer|organic': 'grocery_store',
  'tech|electronics|mobiles': 'online_shopping',
  'cinema|movie': 'entertainment',
  'pharmacy|chemist': 'pharmacy',
  'health|insurance': 'insurance',
  'atm|cash': 'atm',
  'station|fuel|gas': 'gas_station',
  'parking|garage': 'parking'
};

const newMerchants = [];

function inferMerchantType(name) {
  const lower = name.toLowerCase();
  for (const pattern in merchantTypeKeywords) {
    if (new RegExp(pattern).test(lower)) {
      return merchantTypeKeywords[pattern];
    }
  }
  return 'retail_store'; // fallback
}

// Assign highly randomized merchant type codes
const allTypes = Array.from(new Set(Object.values(merchantTypeKeywords)));
const merchantTypeCodes = assignRandomCodes(allTypes);

const merchantProfiles = {};

newMerchants.forEach(merchant => {
  const type = inferMerchantType(merchant);
  const id = generateMerchantID(type, merchantTypeCodes);
  merchantProfiles[merchant] = {
    merchantType: type,
    merchantID: id
  };
  console.log(`${merchant.padEnd(25)} | ${type.padEnd(18)} | Merchant ID: ${id}`);
});

```
## Transaction categories

## Transaction Breakdown

### 0. Description Variables
```javascript
let CARD4='V'+generateRandomDigits(4)
let TRANSACTION_REF=getRandomLetter()+74+generateRandomDigits(8)
```
### 1. Income

*   **Salary Credit**
    *   **Frequency**: User-defined (Weekly, Fortnightly, or Monthly).
    *   **Amount Calculation**:
        *   Net salary per period is calculated based on the provided `annualIncome` and selected `payrollFrequency`.
        *   A simplified tiered net percentage of gross annual income is used:
            *   Income ≤ $50,000: Net is 80% of Gross
            *   Income ≤ $100,000: Net is 70% of Gross
            *   Income ≤ $180,000: Net is 65% of Gross
            *   Income > $180,000: Net is 60% of Gross
    *   **Occurrence**:
        *   Weekly/Fortnightly: On Fridays.
        *   Monthly: On the 15th of the month (or the preceding Friday if the 15th is a weekend).
    *   **Description**: `SALARY CREDIT [EMPLOYER NAME IN CAPS]`

### 2. Savings

*   **Transfer to NAB Saver**
    *   **Frequency**: Occurs on the same day as the Salary Credit.
    *   **Amount**: Approximately 15-25% of the calculated `netSalaryForPeriod` (with a +/- 8% variance applied, determined once per statement), then rounded to the nearest $10.
    *   **Description**: `ONLINE `

### 3. Regular Fixed-Frequency Debits

*   **Rent Payment**
    *   **Frequency**: Weekly, on Mondays.
    *   **Amount**: Base $680.00, with a variance of +/- 15% (applied once per statement; price is consistent within one statement).
    *   **Description**: `INTERNET BPAY [DD/MM] DEFT RENT`

*   **Opal Top Up (Public Transport)**
    *   **Frequency**: Every 9-12 business days.
    *   **Amount**: Base $50.00.
    *   **Description**: `[CARD4] [DD/MM] TRANSPORTFORNSW [MERCHANT_NO][TRANSACTION_DAY_COUNT]`

*   **Microsoft Subscription**
    *   **Frequency**: Monthly, on the 25th of the month.
    *   **Amount**: $16.00 (fixed, no variance).
    *   **Description**: `[CARD4] [DD/MM] MICROSOFT.COM/BILL [MERCHANT_NO][TRANSACTION_DAY_COUNT]`

*   **Netflix Subscription**
    *   **Frequency**: Monthly, on the 5th of the month.
    *   **Amount**: $25.99 (fixed, no variance).
    *   **Description**: `[CARD4] [DD/MM] NETFLIX.COM/BILL [MERCHANT_NO][TRANSACTION_DAY_COUNT]`

*   **Spotify Subscription**
    *   **Frequency**: Monthly, on the 10th of the month.
    *   **Amount**: $13.99 (fixed, no variance).
    *   **Description**: `[CARD4] [DD/MM] SPOTIFY AUS [MERCHANT_NO][TRANSACTION_DAY_COUNT]`

*   **Telco Bill (e.g., Mobile)**
    *   **Frequency**: Monthly, on the 15th of the month.
    *   **Amount**: Base $95.00, variance +/- 15% (applied once per statement).
    *   **Description**: `DIRECT DEBIT [TELSTRA, OPTUS, VODAFONE] MOBILENET`

*   **Insurance Premium**
    *   **Frequency**: Monthly, on the 20th of the month.
    *   **Amount**: Base $180.00, variance +/- 8% (applied once per statement).
    *   **Description**: `DIRECT DEBIT [MEDIBANK, NIB, AHM, BUPA, HCF]INSURANCE PREM`

### 4. Daily & Regular Variable Expenses

*   **Daily Coffee**
    *   **Frequency**: Every weekday (Monday - Friday).
    *   **Amount**: Base $5.80, variance +/- $0.30 (applied once per statement; price is consistent daily within one statement).
    *   **Description**: `[CARD4] [DD/MM] POS WDL [Fetched Cafe Name] [Fetched Cafe Suburb] [11-digit Ref]`. Name and suburb are fetched dynamically via Google Places API. Falls back to "GENERIC COFFEE SHOP" with probabilistic location if API fails.

*   **Gym Membership**
    *   **Frequency**: Monthly, on the 1st of the month.
    *   **Amount**: Base picked randomly of the following values: [21.99, 27.99, 32.99, 36.99, 39.99, 58.99] (applied once per statement).
    *   **Description**: `DIRECT DEBIT ANYTIME FITNESS [Closest Suburb]` (Location is the closest "Anytime Fitness" to account holder's address).

*   **Supermarket Groceries**
    *   **Frequency**: Bi-Weekly, once on Saturdays and the other day random between Monday - Thursday.
    *   **Amount**: Randomly chosen between $100.00 and $150.00 (applied per transaction).
    *   **Description**: `[CARD4] [DD/MM] POS WDL [COLES/WOOLWORTHS/ALDI/HARRIS FARM/IGA] [Closest Suburb] [11-digit Ref]`. Chain randomly chosen. Location is the closest branch of that chain to the account holder's address.

*   **Petrol**
    *   **Frequency**: Approximately once a week on a random weekday (Tuesday-Friday).
    *   **Amount**: Randomly chosen between $60.00 and $90.00 (applied per transaction).
    *   **Description**: `[CARD4] [DD/MM] POS WDL [BP CONNECT/SHELL/METRO PETROLEUM] [Closest Suburb] [11-digit Ref]`. Station randomly chosen. Location is the closest branch of that chain to the account holder's address.

### 5. Occasional & Probabilistic Expenses

*   **Meals Out / Food Delivery**
    *   **Frequency**: Occurs on Wednesdays and Fridays with a probability of ~70%, variance +/- 20% (this probability itself has a slight random fluctuation each check).
    *   **Amount**: Randomly chosen between $20.00 and $75.00 (applied per transaction).
    *   **Description**: `[CARD4] [DD/MM] POS WDL [THAI BLOOM/THE CORNER BISTRO/etc.] [API Suburb/Probabilistic Suburb] [11-digit Ref]` or `[CARD4] [DD/MM] [MERCHANT] [LOCATION_SUBURB] [MERCHANT_NO][TRANSACTION_DAY_COUNT]`. Location for local restaurants uses Google Places API Text Search for "restaurant" in account holder's suburb, or probabilistic fallback.

*   **Shopping (Clothes/Tech)**
    *   **Frequency**: Occurs on the 15th of the month with a probability of ~30%, variance +/- 10% (this probability itself has a slight random fluctuation).
    *   **Amount**: Randomly chosen between $70.00 and $280.00 (applied per transaction).
    *   **Description**: `[CARD4] [DD/MM] POS WDL [UNIQLO/JB HI-FI/DAVID JONES/MYER/HARVEY NORMAN] [Closest Suburb/Probabilistic Hub] [11-digit Ref]`. Store randomly chosen. Location is the closest branch of that chain, or a major shopping hub.

*   **Entertainment (Cinema/Pub)**
    *   **Frequency**: Occurs on Saturdays that fall approximately in the 2nd and 4th week of the month (specifically, day of month > 7 and <= 14, OR day of month > 21 and <= 28). This occurs with a probability of ~60% (this probability itself has a slight random fluctuation).
    *   **Amount**: Randomly chosen between $35.00 and $125.00 (applied per transaction).
    *   **Description**: `[CARD4] [DD/MM] POS WDL [EVENT CINEMAS GEORGE ST/THE ROOFTOP BAR CBD/etc.] [Fixed or API Suburb/Probabilistic Suburb] [11-digit Ref]`. Venue randomly chosen. Location uses Google Places API Text Search for "bar" or "cinema" or is fixed, with probabilistic fallback.

*   **Fast Food**
    *   **Frequency**: Occurs with approximately 25% probability on any given day (i.e., about 1-2 times a week).
    *   **Amount**: Randomly chosen between $11.00 and $25.00 (applied per transaction).
    *   **Description**: `[CARD4] [DD/MM] POS WDL [MCDONALD'S/KFC/etc.] [Closest Suburb] [11-digit Ref]`. Restaurant randomly chosen. Location is the closest branch of that chain to the account holder's address.

### 6. Quarterly Utilities

*   **AGL (Electricity/Gas)**
    *   **Frequency**: Occurs on the 10th every 3 months.
    *   **Amount**: Base $425.00, variance +/- 13% (applied per transaction).
    *   **Description**: `[CARD4] [DD/MM] AGL [12 DIGIT REFERENCE]`

*   **Sydney Water**
    *   **Frequency**: Occurs on the 5th every three months in same month as the Electricity.
    *   **Amount**: Base $220.00, , `INTERNET BPAY [DD/MM] SYDNEY WATER [12 DIGIT REFERENCE]`

## Transaction Sorting & Balance

*   Transactions are first sorted chronologically by date.
*   For transactions occurring on the same date, they are sorted by an internal generation order ID to maintain consistency.
*   A running balance is calculated and updated after each transaction.
