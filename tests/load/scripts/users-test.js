import { sleep } from 'k6';
import { config } from '../utils/config.js';
import { 
  loginUser, 
  getUserProfile,
  logoutUser,
  randomString,
  randomDelay 
} from '../utils/helpers.js';

// Test configuration for users API
export const options = {
  stages: [
    { duration: '1m', target: 15 },  // Ramp up
    { duration: '4m', target: 40 },  // Normal load
    { duration: '2m', target: 70 },  // High load
    { duration: '2m', target: 70 },  // Sustained load
    { duration: '1m', target: 0 },   // Ramp down
  ],
  thresholds: {
    ...config.thresholds,
    'http_req_duration{name:get_profile}': ['p(95)<1000'],
    'http_req_duration{name:login}': ['p(95)<800'],
  },
};

export function setup() {
  console.log('Starting Users Load Test');
  return {};
}

export default function () {
  // Simulate authenticated user session
  const testUser = config.testUsers[Math.floor(Math.random() * config.testUsers.length)];
  
  // Login
  const token = loginUser(testUser.email, testUser.password);
  
  if (token) {
    sleep(randomDelay(0.5, 1));
    
    // Get user profile (main operation being tested)
    getUserProfile(token);
    
    sleep(randomDelay(1, 2));
    
    // Simulate user staying logged in and making multiple profile requests
    const profileRequests = Math.floor(Math.random() * 3) + 1; // 1-3 requests
    
    for (let i = 0; i < profileRequests; i++) {
      sleep(randomDelay(2, 5)); // Simulate user activity between requests
      getUserProfile(token);
    }
    
    // Logout
    sleep(randomDelay(1, 2));
    logoutUser(token);
  }
  
  sleep(randomDelay(1, 3));
}

export function teardown(data) {
  console.log('Users Load Test Completed');
}

// Specific test scenarios for users

export function testConcurrentProfiles() {
  // Test concurrent profile requests with same user
  const testUser = config.testUsers[0];
  const token = loginUser(testUser.email, testUser.password);
  
  if (token) {
    // Make multiple concurrent profile requests
    for (let i = 0; i < 5; i++) {
      getUserProfile(token);
      sleep(0.1); // Very short delay to create concurrent requests
    }
    
    logoutUser(token);
  }
  
  sleep(randomDelay(1, 2));
}

export function testSessionPersistence() {
  // Test long-running user session
  const testUser = config.testUsers[Math.floor(Math.random() * config.testUsers.length)];
  const token = loginUser(testUser.email, testUser.password);
  
  if (token) {
    // Simulate user staying logged in for extended period
    const sessionDuration = Math.floor(Math.random() * 300) + 60; // 1-6 minutes
    const requestInterval = 30; // Request every 30 seconds
    
    for (let elapsed = 0; elapsed < sessionDuration; elapsed += requestInterval) {
      getUserProfile(token);
      sleep(requestInterval);
    }
    
    logoutUser(token);
  }
}

export function testUserSwitching() {
  // Test switching between different user accounts
  for (let i = 0; i < config.testUsers.length; i++) {
    const user = config.testUsers[i];
    const token = loginUser(user.email, user.password);
    
    if (token) {
      getUserProfile(token);
      sleep(randomDelay(0.5, 1));
      logoutUser(token);
    }
    
    sleep(randomDelay(0.5, 1));
  }
}