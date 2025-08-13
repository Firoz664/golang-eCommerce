// Configuration for load tests
export const config = {
  baseURL: __ENV.BASE_URL || 'http://localhost:8080',
  apiVersion: '/api/v1',
  
  // Test scenarios configuration
  scenarios: {
    smoke: {
      users: 1,
      duration: '30s',
      description: 'Smoke test with minimal load'
    },
    load: {
      users: 10,
      duration: '5m',
      description: 'Normal load test'
    },
    stress: {
      users: 50,
      duration: '10m',
      description: 'Stress test with high load'
    },
    spike: {
      users: 100,
      duration: '2m',
      description: 'Spike test with sudden load increase'
    }
  },
  
  // Performance thresholds
  thresholds: {
    http_req_duration: ['p(95)<2000'], // 95% of requests under 2s
    http_req_failed: ['rate<0.1'],     // Error rate under 10%
    http_reqs: ['rate>10'],            // At least 10 requests per second
  },
  
  // Test data
  testUsers: [
    { email: 'user1@test.com', password: 'TestPass123!', firstName: 'John', lastName: 'Doe' },
    { email: 'user2@test.com', password: 'TestPass123!', firstName: 'Jane', lastName: 'Smith' },
    { email: 'user3@test.com', password: 'TestPass123!', firstName: 'Bob', lastName: 'Johnson' },
    { email: 'admin@test.com', password: 'AdminPass123!', firstName: 'Admin', lastName: 'User' }
  ],
  
  testProducts: [
    {
      name: 'Test Product 1',
      description: 'This is a test product for load testing',
      price: 29.99,
      category: 'Electronics',
      stock_quantity: 100,
      sku: 'TEST-001'
    },
    {
      name: 'Test Product 2', 
      description: 'Another test product for load testing',
      price: 49.99,
      category: 'Books',
      stock_quantity: 50,
      sku: 'TEST-002'
    }
  ]
};

// Helper function to get full API URL
export function getApiUrl(endpoint) {
  return `${config.baseURL}${config.apiVersion}${endpoint}`;
}

// Helper function to get health check URL
export function getHealthUrl() {
  return `${config.baseURL}/health`;
}