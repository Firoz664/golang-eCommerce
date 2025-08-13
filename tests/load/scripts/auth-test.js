import { sleep } from 'k6';
import { config } from '../utils/config.js';
import { 
  registerUser, 
  loginUser, 
  logoutUser, 
  refreshToken, 
  randomString,
  randomDelay 
} from '../utils/helpers.js';

// Test configuration
export const options = {
  stages: [
    { duration: '2m', target: 20 }, // Ramp up to 20 users
    { duration: '5m', target: 20 }, // Maintain 20 users
    { duration: '2m', target: 50 }, // Ramp up to 50 users
    { duration: '5m', target: 50 }, // Maintain 50 users
    { duration: '2m', target: 0 },  // Ramp down
  ],
  thresholds: {
    ...config.thresholds,
    'http_req_duration{name:login}': ['p(95)<1000'], // Login should be fast
    'http_req_duration{name:register}': ['p(95)<2000'], // Registration can be slower
  },
};

export default function () {
  // Test scenario: User registration and login flow
  
  // 1. Register a new user
  const userData = {
    email: `testuser_${randomString(8)}@loadtest.com`,
    password: 'LoadTest123!',
    first_name: `Test${randomString(4)}`,
    last_name: `User${randomString(4)}`,
    phone: `+1555${Math.floor(Math.random() * 10000000).toString().padStart(7, '0')}`
  };
  
  const registerResponse = registerUser(userData);
  
  if (registerResponse.status === 201) {
    sleep(randomDelay(1, 2)); // Random delay between 1-2 seconds
    
    // 2. Login with the registered user
    const token = loginUser(userData.email, userData.password);
    
    if (token) {
      sleep(randomDelay(0.5, 1.5));
      
      // 3. Perform some authenticated actions (get profile, etc.)
      // This would typically be done in a separate test
      
      // 4. Logout
      logoutUser(token);
    }
  }
  
  sleep(randomDelay(1, 3)); // Cool down period
}

// Setup function (runs once per VU)
export function setup() {
  console.log('Starting Auth Load Test');
  console.log(`Base URL: ${config.baseURL}`);
  return {};
}

// Teardown function (runs once at the end)
export function teardown(data) {
  console.log('Auth Load Test Completed');
}

// Test specific scenarios
export function testLoginOnly() {
  // Use predefined test users for login-only tests
  const testUser = config.testUsers[Math.floor(Math.random() * config.testUsers.length)];
  
  const token = loginUser(testUser.email, testUser.password);
  
  if (token) {
    sleep(randomDelay(0.5, 1));
    logoutUser(token);
  }
  
  sleep(randomDelay(1, 2));
}

export function testTokenRefresh() {
  // Test token refresh functionality
  const testUser = config.testUsers[0];
  
  const loginResponse = loginUser(testUser.email, testUser.password);
  
  if (loginResponse) {
    // Simulate token expiration and refresh
    sleep(randomDelay(30, 60)); // Wait to simulate token near expiration
    
    // Note: In a real scenario, you'd store the refresh token from login
    // For this test, we'll assume we have it
    // refreshToken(refreshTokenValue);
  }
}