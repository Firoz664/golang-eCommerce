import http from 'k6/http';
import { check } from 'k6';
import { getApiUrl } from './config.js';

// Common HTTP headers
export const headers = {
  'Content-Type': 'application/json',
  'Accept': 'application/json',
  'User-Agent': 'k6-load-test/1.0'
};

// Helper to create auth headers with token
export function authHeaders(token) {
  return {
    ...headers,
    'Authorization': `Bearer ${token}`
  };
}

// Register a new user
export function registerUser(userData) {
  const response = http.post(
    getApiUrl('/auth/register'),
    JSON.stringify(userData),
    { headers }
  );
  
  check(response, {
    'registration status is 201': (r) => r.status === 201,
    'registration response has user data': (r) => r.json().data && r.json().data.id,
  });
  
  return response;
}

// Login user and return token
export function loginUser(email, password) {
  const response = http.post(
    getApiUrl('/auth/login'),
    JSON.stringify({ email, password }),
    { headers }
  );
  
  check(response, {
    'login status is 200': (r) => r.status === 200,
    'login response has token': (r) => r.json().data && r.json().data.access_token,
  });
  
  if (response.status === 200) {
    return response.json().data.access_token;
  }
  
  return null;
}

// Create a product (requires admin token)
export function createProduct(token, productData) {
  const response = http.post(
    getApiUrl('/products'),
    JSON.stringify(productData),
    { headers: authHeaders(token) }
  );
  
  check(response, {
    'product creation status is 201': (r) => r.status === 201,
    'product response has data': (r) => r.json().data && r.json().data.id,
  });
  
  return response;
}

// Get products list
export function getProducts(params = {}) {
  const queryString = Object.keys(params).length > 0 
    ? '?' + Object.entries(params).map(([k, v]) => `${k}=${v}`).join('&')
    : '';
    
  const response = http.get(
    getApiUrl('/products') + queryString,
    { headers }
  );
  
  check(response, {
    'get products status is 200': (r) => r.status === 200,
    'get products response has data': (r) => r.json().data,
  });
  
  return response;
}

// Get single product by ID
export function getProduct(productId) {
  const response = http.get(
    getApiUrl(`/products/${productId}`),
    { headers }
  );
  
  check(response, {
    'get product status is 200': (r) => r.status === 200,
    'get product response has data': (r) => r.json().data && r.json().data.id,
  });
  
  return response;
}

// Get user profile
export function getUserProfile(token) {
  const response = http.get(
    getApiUrl('/users/me'),
    { headers: authHeaders(token) }
  );
  
  check(response, {
    'get profile status is 200': (r) => r.status === 200,
    'get profile response has user data': (r) => r.json().data && r.json().data.email,
  });
  
  return response;
}

// Health check
export function healthCheck() {
  const response = http.get(`${__ENV.BASE_URL || 'http://localhost:8080'}/health`);
  
  check(response, {
    'health check status is 200': (r) => r.status === 200,
    'health check response is valid': (r) => r.json().status === 'ok',
  });
  
  return response;
}

// Logout user
export function logoutUser(token) {
  const response = http.post(
    getApiUrl('/auth/logout'),
    {},
    { headers: authHeaders(token) }
  );
  
  check(response, {
    'logout status is 200': (r) => r.status === 200,
  });
  
  return response;
}

// Refresh token
export function refreshToken(refreshToken) {
  const response = http.post(
    getApiUrl('/auth/refresh'),
    JSON.stringify({ refresh_token: refreshToken }),
    { headers }
  );
  
  check(response, {
    'refresh token status is 200': (r) => r.status === 200,
    'refresh token response has new token': (r) => r.json().data && r.json().data.access_token,
  });
  
  return response;
}

// Random delay helper
export function randomDelay(min = 1, max = 3) {
  const delay = Math.random() * (max - min) + min;
  return delay * 1000; // Convert to milliseconds
}

// Generate random string
export function randomString(length = 8) {
  const chars = 'ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz0123456789';
  let result = '';
  for (let i = 0; i < length; i++) {
    result += chars.charAt(Math.floor(Math.random() * chars.length));
  }
  return result;
}