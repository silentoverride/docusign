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
  const store = String(Math.floor(Math.random() * 999) + 100);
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
  'clothing|department|book': 'retail_store',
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

const newMerchants = ['woolworths', 'kfc', 'kmart'];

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


const TRANSACTION_COUNTER_START = Math.floor(Math.random() * (250 - 50 + 1)) + 50;

function calculateTransactionCount(purchaseDate, statementStartDate) {
  const diffTime = Math.abs(purchaseDate - statementStartDate);
  const diffDays = Math.ceil(diffTime / (1000 * 60 * 60 * 24)); 
  return TRANSACTION_COUNTER_START + diffDays;
}


function createCardTransactionRef(merchantId, purchaseDate, statementStartDate) {
  const transactionCount = calculateTransactionCount(purchaseDate, statementStartDate);
  const CARD_TRANSACTION_REF = `${merchantId}${transactionCount}`;
  return CARD_TRANSACTION_REF;
}
