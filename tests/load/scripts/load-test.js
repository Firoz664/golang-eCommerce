import { sleep } from 'k6';
import { config } from '../utils/config.js';
import { 
  registerUser, 
  loginUser, 
  getProducts, 
  getProduct,
  getUserProfile,
  healthCheck,
  randomString,
  randomDelay 
} from '../utils/helpers.js';

// Comprehensive load test covering all major API endpoints
export const options = {
  stages: [
    { duration: '2m', target: 20 },   // Ramp up to 20 users
    { duration: '5m', target: 20 },   // Stay at 20 users
    { duration: '2m', target: 40 },   // Ramp up to 40 users
    { duration: '5m', target: 40 },   // Stay at 40 users
    { duration: '2m', target: 60 },   // Ramp up to 60 users
    { duration: '5m', target: 60 },   // Stay at 60 users
    { duration: '3m', target: 0 },    // Ramp down to 0 users
  ],
  thresholds: {
    http_req_duration: ['p(95)<3000'],     // 95% of requests under 3s
    http_req_failed: ['rate<0.05'],        // Error rate under 5%
    http_reqs: ['rate>30'],                // At least 30 requests per second
    'http_req_duration{name:health}': ['p(99)<500'],        // Health checks very fast
    'http_req_duration{name:login}': ['p(95)<1500'],        // Login under 1.5s
    'http_req_duration{name:get_products}': ['p(95)<2000'], // Product listing under 2s
    'http_req_duration{name:get_profile}': ['p(95)<1000'],  // Profile under 1s
  },
};

export function setup() {
  console.log('=== Starting Comprehensive Load Test ===');
  console.log(`Target URL: ${config.baseURL}`);
  console.log('Test will simulate realistic user behavior across all endpoints');
  
  // Verify system is healthy before starting
  const healthResponse = healthCheck();
  if (healthResponse.status !== 200) {
    throw new Error('System health check failed - aborting test');
  }
  
  return {};
}

export default function () {
  // Simulate realistic user journey
  const userJourney = Math.random();
  
  if (userJourney < 0.1) {
    // 10% - New user registration and first-time experience
    newUserJourney();
  } else if (userJourney < 0.7) {
    // 60% - Returning user browsing products
    browsingUserJourney();
  } else if (userJourney < 0.9) {
    // 20% - Authenticated user with profile access
    authenticatedUserJourney();
  } else {
    // 10% - Health check and system monitoring
    systemMonitoringJourney();
  }
  
  sleep(randomDelay(1, 4)); // Variable think time between user actions
}

function newUserJourney() {
  console.log('Executing: New User Journey');
  
  // 1. Health check (user loading the app)
  healthCheck();
  sleep(randomDelay(0.5, 1));
  
  // 2. Browse products without authentication
  getProducts();
  sleep(randomDelay(2, 4)); // User spends time browsing
  
  // 3. Look at specific products
  const browseResponse = getProducts({ limit: 10 });
  if (browseResponse.status === 200 && browseResponse.json().data.products) {
    const products = browseResponse.json().data.products;
    if (products.length > 0) {
      const randomProduct = products[Math.floor(Math.random() * products.length)];
      sleep(randomDelay(1, 2));
      getProduct(randomProduct.id);
    }
  }
  
  sleep(randomDelay(2, 4)); // User considers registering
  
  // 4. Register new account
  const newUser = {
    email: `loadtest_${randomString(8)}@example.com`,
    password: 'LoadTest123!',
    first_name: `User${randomString(4)}`,
    last_name: `Test${randomString(4)}`,
    phone: `+1555${Math.floor(Math.random() * 10000000).toString().padStart(7, '0')}`
  };
  
  registerUser(newUser);
  sleep(randomDelay(1, 2));
  
  // 5. Login with new account
  const token = loginUser(newUser.email, newUser.password);
  if (token) {
    sleep(randomDelay(0.5, 1));
    
    // 6. Check profile
    getUserProfile(token);
    sleep(randomDelay(1, 2));
    
    // 7. Browse more products as authenticated user
    getProducts({ limit: 20 });
  }
}

function browsingUserJourney() {
  console.log('Executing: Browsing User Journey');
  
  // 1. Quick health check
  healthCheck();
  sleep(randomDelay(0.2, 0.5));
  
  // 2. Browse products with different filters
  const searchScenarios = [
    {},
    { category: 'Electronics' },
    { search: 'test' },
    { min_price: 10, max_price: 100 },
    { page: 2, limit: 15 }
  ];
  
  const scenario = searchScenarios[Math.floor(Math.random() * searchScenarios.length)];
  const listResponse = getProducts(scenario);
  sleep(randomDelay(1, 3));
  
  // 3. View specific products
  if (listResponse.status === 200 && listResponse.json().data.products) {
    const products = listResponse.json().data.products;
    const numProductsToView = Math.min(Math.floor(Math.random() * 3) + 1, products.length);
    
    for (let i = 0; i < numProductsToView; i++) {
      const product = products[Math.floor(Math.random() * products.length)];
      sleep(randomDelay(0.5, 1));
      getProduct(product.id);
      sleep(randomDelay(2, 5)); // User reads product details
    }
  }
  
  // 4. Additional browsing with different parameters
  sleep(randomDelay(1, 2));
  getProducts({ page: Math.floor(Math.random() * 3) + 1, limit: 10 });
}

function authenticatedUserJourney() {
  console.log('Executing: Authenticated User Journey');
  
  // 1. Login with existing test user
  const testUser = config.testUsers[Math.floor(Math.random() * config.testUsers.length)];
  const token = loginUser(testUser.email, testUser.password);
  
  if (token) {
    // 2. Check profile
    getUserProfile(token);
    sleep(randomDelay(1, 2));
    
    // 3. Browse products as authenticated user
    getProducts({ limit: 25 });
    sleep(randomDelay(1, 3));
    
    // 4. Multiple profile checks (user navigating back to profile)
    for (let i = 0; i < Math.floor(Math.random() * 3) + 1; i++) {
      sleep(randomDelay(5, 10)); // User does other activities
      getUserProfile(token);
    }
    
    // 5. Final product browsing session
    const finalBrowse = getProducts({ page: Math.floor(Math.random() * 2) + 1 });
    if (finalBrowse.status === 200 && finalBrowse.json().data.products) {
      const products = finalBrowse.json().data.products;
      if (products.length > 0) {
        sleep(randomDelay(1, 2));
        const product = products[0];
        getProduct(product.id);
      }
    }
  }
}

function systemMonitoringJourney() {
  console.log('Executing: System Monitoring Journey');
  
  // Simulate monitoring systems hitting health endpoints
  for (let i = 0; i < 5; i++) {
    healthCheck();
    sleep(randomDelay(0.1, 0.5)); // Quick successive health checks
  }
  
  // Some monitoring might also check if product endpoints are responsive
  sleep(randomDelay(1, 2));
  getProducts({ limit: 1 }); // Minimal product query for monitoring
}

export function teardown(data) {
  console.log('=== Load Test Completed ===');
  console.log('Results should be available in the CSV output file');
  console.log('Check metrics for:');
  console.log('- Response times across all endpoints');
  console.log('- Error rates during peak load');
  console.log('- System stability under sustained load');
}