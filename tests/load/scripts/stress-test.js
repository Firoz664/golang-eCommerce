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

// Stress test to find system breaking points
export const options = {
  stages: [
    { duration: '2m', target: 50 },   // Ramp up to 50 users
    { duration: '3m', target: 100 },  // Ramp up to 100 users
    { duration: '2m', target: 150 },  // Ramp up to 150 users
    { duration: '3m', target: 200 },  // Ramp up to 200 users
    { duration: '2m', target: 250 },  // Ramp up to 250 users
    { duration: '5m', target: 250 },  // Stay at 250 users
    { duration: '2m', target: 300 },  // Push to 300 users
    { duration: '3m', target: 300 },  // Maintain high load
    { duration: '3m', target: 0 },    // Ramp down
  ],
  thresholds: {
    http_req_duration: ['p(95)<5000'],     // Allow higher response times under stress
    http_req_failed: ['rate<0.2'],         // Allow higher error rate (20%) under stress
    http_reqs: ['rate>50'],                // Expect higher throughput
    'http_req_duration{name:health}': ['p(99)<1000'],       // Health should still be reasonable
  },
};

export function setup() {
  console.log('=== Starting Stress Test ===');
  console.log('WARNING: This test will push the system to its limits');
  console.log(`Target URL: ${config.baseURL}`);
  console.log('Monitoring system resources is recommended during this test');
  
  // Verify system is healthy before stress testing
  const healthResponse = healthCheck();
  if (healthResponse.status !== 200) {
    throw new Error('System health check failed - aborting stress test');
  }
  
  // Pre-populate some test data
  console.log('Pre-populating test data...');
  const testUser = config.testUsers[0];
  const token = loginUser(testUser.email, testUser.password);
  
  if (token) {
    // Create some products for stress testing if admin token available
    console.log('Test data preparation completed');
  }
  
  return { testDataReady: true };
}

export default function () {
  // Under stress, simulate more aggressive user behavior
  const stressScenario = Math.random();
  
  if (stressScenario < 0.3) {
    // 30% - Aggressive browsing (rapid requests)
    aggressiveBrowsing();
  } else if (stressScenario < 0.6) {
    // 30% - Concurrent authentication attempts
    concurrentAuth();
  } else if (stressScenario < 0.8) {
    // 20% - Heavy product loading
    heavyProductLoading();
  } else {
    // 20% - Mixed load with minimal delays
    rapidMixedOperations();
  }
  
  // Shorter delays under stress test
  sleep(randomDelay(0.1, 1));
}

function aggressiveBrowsing() {
  // Rapid-fire product requests
  for (let i = 0; i < Math.floor(Math.random() * 5) + 3; i++) {
    getProducts({ 
      page: Math.floor(Math.random() * 10) + 1,
      limit: Math.floor(Math.random() * 50) + 10
    });
    sleep(randomDelay(0.1, 0.3)); // Very short delays
  }
  
  // Rapid product detail views
  const listResponse = getProducts({ limit: 20 });
  if (listResponse.status === 200 && listResponse.json().data.products) {
    const products = listResponse.json().data.products;
    const viewCount = Math.min(5, products.length);
    
    for (let i = 0; i < viewCount; i++) {
      const product = products[Math.floor(Math.random() * products.length)];
      getProduct(product.id);
      sleep(randomDelay(0.05, 0.2)); // Minimal delay
    }
  }
}

function concurrentAuth() {
  // Multiple rapid authentication attempts
  const attempts = Math.floor(Math.random() * 3) + 2; // 2-4 attempts
  
  for (let i = 0; i < attempts; i++) {
    if (Math.random() < 0.7) {
      // 70% existing user login
      const testUser = config.testUsers[Math.floor(Math.random() * config.testUsers.length)];
      const token = loginUser(testUser.email, testUser.password);
      
      if (token) {
        // Rapid profile access
        getUserProfile(token);
        sleep(randomDelay(0.1, 0.5));
        getUserProfile(token); // Double check
      }
    } else {
      // 30% new user registration under stress
      const newUser = {
        email: `stress_${randomString(10)}@example.com`,
        password: 'StressTest123!',
        first_name: `Stress${randomString(4)}`,
        last_name: `User${randomString(4)}`,
        phone: `+1555${Math.floor(Math.random() * 10000000).toString().padStart(7, '0')}`
      };
      
      registerUser(newUser);
    }
    
    sleep(randomDelay(0.1, 0.3));
  }
}

function heavyProductLoading() {
  // Stress test product endpoints with large result sets
  const heavyQueries = [
    { limit: 100 }, // Large page size
    { page: 1, limit: 50 },
    { page: 2, limit: 50 },
    { search: 'test', limit: 100 },
    { category: 'Electronics', limit: 75 },
    { min_price: 1, max_price: 1000, limit: 100 }
  ];
  
  for (const query of heavyQueries) {
    getProducts(query);
    sleep(randomDelay(0.1, 0.5)); // Short delay between heavy requests
  }
  
  // Follow up with rapid individual product requests
  sleep(randomDelay(0.2, 0.5));
  
  for (let i = 0; i < 10; i++) {
    // Generate random product IDs (some will fail, which is expected under stress)
    const randomId = randomString(24); // MongoDB ObjectId length
    getProduct(randomId);
    sleep(randomDelay(0.05, 0.2));
  }
}

function rapidMixedOperations() {
  // Mix of all operations with minimal delays
  healthCheck();
  sleep(randomDelay(0.05, 0.1));
  
  getProducts({ limit: 20 });
  sleep(randomDelay(0.05, 0.1));
  
  // Quick auth
  const testUser = config.testUsers[Math.floor(Math.random() * config.testUsers.length)];
  const token = loginUser(testUser.email, testUser.password);
  
  if (token) {
    getUserProfile(token);
    sleep(randomDelay(0.05, 0.1));
    
    getProducts({ page: 2, limit: 30 });
    sleep(randomDelay(0.05, 0.1));
    
    getUserProfile(token); // Second profile check
  }
  
  // More product browsing
  getProducts({ search: 'test' });
  sleep(randomDelay(0.05, 0.1));
  
  healthCheck(); // Health check under load
}

export function teardown(data) {
  console.log('=== Stress Test Completed ===');
  console.log('System has been pushed to its limits');
  console.log('Key metrics to analyze:');
  console.log('- At what load level did response times degrade significantly?');
  console.log('- What was the error rate at peak load?');
  console.log('- Did the system recover gracefully during ramp-down?');
  console.log('- Which endpoints were most affected by high load?');
  
  // Final health check to see if system recovered
  console.log('Performing post-stress health check...');
  sleep(5); // Wait a moment for system to stabilize
  
  const recoveryCheck = healthCheck();
  if (recoveryCheck.status === 200) {
    console.log('✓ System appears to have recovered from stress test');
  } else {
    console.log('⚠ System may still be recovering from stress test');
  }
}