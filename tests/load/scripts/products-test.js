import { sleep } from 'k6';
import { config } from '../utils/config.js';
import { 
  getProducts, 
  getProduct, 
  createProduct,
  loginUser,
  randomString,
  randomDelay 
} from '../utils/helpers.js';

// Test configuration for products API
export const options = {
  stages: [
    { duration: '1m', target: 10 },  // Ramp up
    { duration: '3m', target: 30 },  // Normal load
    { duration: '2m', target: 60 },  // High load
    { duration: '3m', target: 60 },  // Sustained high load
    { duration: '1m', target: 0 },   // Ramp down
  ],
  thresholds: {
    ...config.thresholds,
    'http_req_duration{name:get_products}': ['p(95)<1500'],
    'http_req_duration{name:get_product}': ['p(95)<1000'],
    'http_req_duration{name:create_product}': ['p(95)<2000'],
  },
};

let adminToken;
let productIds = [];

export function setup() {
  console.log('Starting Products Load Test');
  
  // Login as admin user to create products
  const adminUser = config.testUsers.find(user => user.email.includes('admin')) || config.testUsers[0];
  adminToken = loginUser(adminUser.email, adminUser.password);
  
  // Create some test products for reading operations
  if (adminToken) {
    for (let i = 0; i < 5; i++) {
      const productData = {
        ...config.testProducts[i % config.testProducts.length],
        name: `Load Test Product ${i + 1}`,
        sku: `LOAD-TEST-${randomString(6)}`
      };
      
      const response = createProduct(adminToken, productData);
      if (response.status === 201 && response.json().data) {
        productIds.push(response.json().data.id);
      }
    }
  }
  
  return { adminToken, productIds };
}

export default function (data) {
  // Simulate different user behaviors
  const scenario = Math.random();
  
  if (scenario < 0.7) {
    // 70% - Browse products (most common scenario)
    browseProducts();
  } else if (scenario < 0.9) {
    // 20% - Search and filter products
    searchProducts();
  } else {
    // 10% - Admin operations (if token available)
    if (data.adminToken) {
      adminOperations(data.adminToken);
    } else {
      browseProducts(); // Fallback to browsing
    }
  }
  
  sleep(randomDelay(1, 3));
}

function browseProducts() {
  // Get products list
  const listResponse = getProducts();
  
  if (listResponse.status === 200 && listResponse.json().data) {
    const products = listResponse.json().data.products || [];
    
    if (products.length > 0) {
      sleep(randomDelay(0.5, 1.5));
      
      // Get details of a random product
      const randomProduct = products[Math.floor(Math.random() * products.length)];
      getProduct(randomProduct.id);
    }
  }
}

function searchProducts() {
  // Test various search and filter scenarios
  const searchScenarios = [
    { search: 'test' },
    { category: 'Electronics' },
    { min_price: 10, max_price: 100 },
    { page: 1, limit: 20 },
    { is_active: true }
  ];
  
  const scenario = searchScenarios[Math.floor(Math.random() * searchScenarios.length)];
  getProducts(scenario);
  
  sleep(randomDelay(0.5, 1));
}

function adminOperations(token) {
  // Create a new product
  const productData = {
    name: `Admin Load Test Product ${randomString(6)}`,
    description: `Created during load test at ${new Date().toISOString()}`,
    price: Math.floor(Math.random() * 100) + 10,
    category: ['Electronics', 'Books', 'Clothing'][Math.floor(Math.random() * 3)],
    stock_quantity: Math.floor(Math.random() * 100) + 1,
    sku: `ADMIN-${randomString(8)}`
  };
  
  createProduct(token, productData);
  
  sleep(randomDelay(1, 2));
}

export function teardown(data) {
  console.log('Products Load Test Completed');
  console.log(`Created ${data.productIds ? data.productIds.length : 0} test products`);
}

// Specific test scenarios for products

export function testProductSearch() {
  // Focus on search performance
  const searchTerms = ['test', 'product', 'electronics', 'book'];
  const term = searchTerms[Math.floor(Math.random() * searchTerms.length)];
  
  getProducts({ search: term });
  sleep(randomDelay(0.5, 1));
}

export function testProductFiltering() {
  // Test filtering performance
  const filters = [
    { category: 'Electronics', min_price: 50 },
    { max_price: 100, is_active: true },
    { page: 2, limit: 50 }
  ];
  
  const filter = filters[Math.floor(Math.random() * filters.length)];
  getProducts(filter);
  sleep(randomDelay(0.5, 1));
}

export function testProductPagination() {
  // Test pagination with different page sizes
  const pageSizes = [10, 20, 50, 100];
  const pageSize = pageSizes[Math.floor(Math.random() * pageSizes.length)];
  const page = Math.floor(Math.random() * 5) + 1;
  
  getProducts({ page, limit: pageSize });
  sleep(randomDelay(0.5, 1));
}