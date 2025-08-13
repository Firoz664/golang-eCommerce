import http from 'k6/http';
import { check, sleep } from 'k6';
import { config, getApiUrl } from '../utils/config.js';
import { 
  loginUser, 
  authHeaders,
  randomDelay 
} from '../utils/helpers.js';

// Test configuration for MFA/OTP API
export const options = {
  stages: [
    { duration: '30s', target: 5 },   // Gentle ramp up (MFA is sensitive)
    { duration: '2m', target: 15 },   // Normal load
    { duration: '1m', target: 25 },   // Higher load
    { duration: '2m', target: 25 },   // Sustained load
    { duration: '30s', target: 0 },   // Ramp down
  ],
  thresholds: {
    ...config.thresholds,
    'http_req_duration{name:mfa_setup}': ['p(95)<2000'],
    'http_req_duration{name:mfa_status}': ['p(95)<1000'],
    'http_req_duration{name:otp_send}': ['p(95)<3000'], // OTP sending can be slower
  },
};

export function setup() {
  console.log('Starting MFA/OTP Load Test');
  return {};
}

export default function () {
  // Test various MFA/OTP scenarios
  const scenario = Math.random();
  
  if (scenario < 0.4) {
    // 40% - Test MFA status check (most common)
    testMFAStatus();
  } else if (scenario < 0.7) {
    // 30% - Test OTP sending
    testOTPSending();
  } else {
    // 30% - Test MFA setup flow
    testMFASetup();
  }
  
  sleep(randomDelay(2, 5)); // Longer delay for MFA operations
}

function testMFAStatus() {
  const testUser = config.testUsers[Math.floor(Math.random() * config.testUsers.length)];
  const token = loginUser(testUser.email, testUser.password);
  
  if (token) {
    // Check MFA status
    const response = http.get(
      getApiUrl('/mfa/status'),
      { headers: authHeaders(token) }
    );
    
    check(response, {
      'MFA status check is 200': (r) => r.status === 200,
      'MFA status response is valid': (r) => r.json().data !== undefined,
    });
    
    sleep(randomDelay(0.5, 1));
  }
}

function testOTPSending() {
  // Test OTP sending to phone/email
  const otpData = {
    phone: `+1555${Math.floor(Math.random() * 10000000).toString().padStart(7, '0')}`,
    type: Math.random() > 0.5 ? 'sms' : 'email'
  };
  
  const response = http.post(
    getApiUrl('/otp/send'),
    JSON.stringify(otpData),
    { headers: { 'Content-Type': 'application/json' } }
  );
  
  check(response, {
    'OTP send request processed': (r) => r.status === 200 || r.status === 201,
    'OTP send response is valid': (r) => r.json().message !== undefined,
  });
  
  sleep(randomDelay(1, 2));
}

function testMFASetup() {
  const testUser = config.testUsers[Math.floor(Math.random() * config.testUsers.length)];
  const token = loginUser(testUser.email, testUser.password);
  
  if (token) {
    // Initiate MFA setup
    const setupResponse = http.post(
      getApiUrl('/mfa/setup'),
      JSON.stringify({}),
      { headers: authHeaders(token) }
    );
    
    check(setupResponse, {
      'MFA setup initiated': (r) => r.status === 200 || r.status === 201,
      'MFA setup response has QR data': (r) => {
        const data = r.json().data;
        return data && (data.qr_code || data.secret);
      },
    });
    
    sleep(randomDelay(1, 2));
    
    // Check status after setup attempt
    const statusResponse = http.get(
      getApiUrl('/mfa/status'),
      { headers: authHeaders(token) }
    );
    
    check(statusResponse, {
      'MFA status after setup is 200': (r) => r.status === 200,
    });
  }
}

export function teardown(data) {
  console.log('MFA/OTP Load Test Completed');
}

// Specific test scenarios for MFA/OTP

export function testOTPVerification() {
  // Test OTP verification flow
  const otpData = {
    phone: '+15551234567',
    type: 'sms'
  };
  
  // Send OTP
  const sendResponse = http.post(
    getApiUrl('/otp/send'),
    JSON.stringify(otpData),
    { headers: { 'Content-Type': 'application/json' } }
  );
  
  if (sendResponse.status === 200 || sendResponse.status === 201) {
    sleep(randomDelay(2, 3));
    
    // Attempt verification with dummy code
    const verifyResponse = http.post(
      getApiUrl('/otp/verify'),
      JSON.stringify({
        phone: otpData.phone,
        code: '123456' // This will fail, but tests the endpoint
      }),
      { headers: { 'Content-Type': 'application/json' } }
    );
    
    check(verifyResponse, {
      'OTP verify response received': (r) => r.status !== undefined,
      'OTP verify handled correctly': (r) => r.status === 400 || r.status === 401, // Expected failure
    });
  }
  
  sleep(randomDelay(1, 2));
}

export function testMFABackupCodes() {
  const testUser = config.testUsers[0];
  const token = loginUser(testUser.email, testUser.password);
  
  if (token) {
    // Generate backup codes
    const backupResponse = http.post(
      getApiUrl('/mfa/backup-codes'),
      JSON.stringify({}),
      { headers: authHeaders(token) }
    );
    
    check(backupResponse, {
      'Backup codes generation processed': (r) => r.status === 200 || r.status === 201,
      'Backup codes response is valid': (r) => r.json().data !== undefined,
    });
    
    sleep(randomDelay(1, 2));
  }
}

export function testOTPResend() {
  // Test OTP resend functionality
  const otpData = {
    phone: '+15551234567',
    type: 'sms'
  };
  
  // Initial send
  http.post(
    getApiUrl('/otp/send'),
    JSON.stringify(otpData),
    { headers: { 'Content-Type': 'application/json' } }
  );
  
  sleep(randomDelay(1, 2));
  
  // Resend
  const resendResponse = http.post(
    getApiUrl('/otp/resend'),
    JSON.stringify(otpData),
    { headers: { 'Content-Type': 'application/json' } }
  );
  
  check(resendResponse, {
    'OTP resend processed': (r) => r.status === 200 || r.status === 201,
    'OTP resend response is valid': (r) => r.json().message !== undefined,
  });
  
  sleep(randomDelay(1, 2));
}