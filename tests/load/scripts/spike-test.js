import { sleep } from 'k6';
import { config } from '../utils/config.js';
import { 
  loginUser, 
  getProducts, 
  getUserProfile,
  healthCheck,
  randomDelay 
} from '../utils/helpers.js';

// Spike test to test system behavior under sudden load increases
export const options = {
  stages: [
    { duration: '1m', target: 10 },   // Normal load
    { duration: '30s', target: 200 }, // Sudden spike to 200 users
    { duration: '2m', target: 200 },  // Maintain spike
    { duration: '30s', target: 10 },  // Quick drop back to normal
    { duration: '2m', target: 10 },   // Normal load recovery
    { duration: '30s', target: 300 }, // Even bigger spike
    { duration: '1m', target: 300 },  // Brief high load
    { duration: '1m', target: 0 },    // Complete ramp down
  ],
  thresholds: {
    http_req_duration: ['p(95)<4000'],     // Allow higher response times during spikes
    http_req_failed: ['rate<0.15'],        // 15% error rate acceptable during spikes
    'http_req_duration{name:health}': ['p(99)<2000'], // Health checks should be more resilient
  },
};

export function setup() {
  console.log('=== Starting Spike Test ===');
  console.log('This test simulates sudden traffic spikes (e.g., viral content, sales events)');
  console.log(`Target URL: ${config.baseURL}`);
  
  const healthResponse = healthCheck();
  if (healthResponse.status !== 200) {
    throw new Error('System health check failed - aborting spike test');
  }
  
  return {};
}

export default function () {
  // During spike test, focus on most common operations
  const operation = Math.random();
  
  if (operation < 0.5) {
    // 50% - Product browsing (most common during traffic spikes)
    rapidProductBrowsing();
  } else if (operation < 0.8) {
    // 30% - Authentication attempts (users trying to access accounts)
    quickAuthentication();
  } else {
    // 20% - Health monitoring (systems checking if site is up)
    systemHealthCheck();
  }
  
  // Minimal delays during spike
  sleep(randomDelay(0.1, 0.5));
}

function rapidProductBrowsing() {
  // Quick product list access
  getProducts({ limit: 10 });
  
  // Maybe check one product detail
  if (Math.random() < 0.3) {
    sleep(randomDelay(0.1, 0.3));
    // Use a known good product ID or generate random (some will fail)
    getProducts({ limit: 1 }); // Get just one product to extract ID
  }
}

function quickAuthentication() {
  // Fast login attempt
  const testUser = config.testUsers[Math.floor(Math.random() * config.testUsers.length)];
  const token = loginUser(testUser.email, testUser.password);
  
  if (token) {
    // Quick profile check
    getUserProfile(token);
  }
}

function systemHealthCheck() {
  // Multiple quick health checks (monitoring systems during spike)
  for (let i = 0; i < 3; i++) {
    healthCheck();
    sleep(randomDelay(0.05, 0.2));
  }
}

export function teardown(data) {
  console.log('=== Spike Test Completed ===');
  console.log('Analysis focus:');
  console.log('- How quickly did the system respond to traffic spikes?');
  console.log('- Were there any cascading failures during sudden load increases?');
  console.log('- How fast did the system recover when load decreased?');
  console.log('- Did auto-scaling (if implemented) respond appropriately?');
  
  // Check system health after spikes
  sleep(10); // Wait for system to stabilize
  const finalHealth = healthCheck();
  console.log(`Final health check: ${finalHealth.status === 200 ? 'PASSED' : 'FAILED'}`);
}