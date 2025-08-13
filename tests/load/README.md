# Load Testing Suite for Golang E-commerce API

This directory contains comprehensive load and performance tests for the Golang e-commerce API using k6.

## Prerequisites

1. **k6 Installation**:
   ```bash
   # Linux (Ubuntu/Debian)
   sudo apt update && sudo apt install -y k6
   
   # macOS (Homebrew)
   brew install k6
   
   # Windows (Chocolatey)
   choco install k6
   
   # Or download from: https://k6.io/docs/getting-started/installation/
   ```

2. **API Server Running**:
   - Ensure the Golang API server is running on `http://localhost:8080`
   - Or set the `BASE_URL` environment variable to point to your server

## Test Structure

### Test Files

- **`auth-test.js`** - Authentication endpoints (register, login, logout)
- **`products-test.js`** - Product endpoints (CRUD operations, search, filtering)
- **`users-test.js`** - User profile endpoints
- **`mfa-test.js`** - MFA and OTP endpoints
- **`load-test.js`** - Comprehensive load test across all endpoints
- **`stress-test.js`** - Stress test to find system breaking points
- **`spike-test.js`** - Spike test for sudden traffic increases

### Utility Files

- **`utils/config.js`** - Test configuration and scenarios
- **`utils/helpers.js`** - Reusable functions for API interactions

## Running Tests

### Individual Endpoint Tests

```bash
# Test authentication endpoints
npm run test:auth

# Test product endpoints  
npm run test:products

# Test user endpoints
npm run test:users

# Test MFA/OTP endpoints
npm run test:mfa
```

### Comprehensive Tests

```bash
# Run all endpoint tests
npm run test:all

# Run comprehensive load test
npm run test:load

# Run stress test
npm run test:stress

# Run spike test
k6 run scripts/spike-test.js
```

### Custom Test Execution

```bash
# Run with custom environment
BASE_URL=https://api.example.com k6 run scripts/load-test.js

# Run with specific virtual users and duration
k6 run --vus 50 --duration 10m scripts/load-test.js

# Run with detailed output
k6 run --out csv=results/custom-test.csv scripts/load-test.js

# Run with JSON output for analysis
k6 run --out json=results/test-results.json scripts/load-test.js
```

## Test Scenarios

### Load Test Scenarios

1. **Smoke Test** (1 user, 30s)
   - Basic functionality verification
   - Minimal load to ensure endpoints work

2. **Load Test** (10-60 users, 5-15 minutes)
   - Normal expected traffic
   - Realistic user behavior simulation

3. **Stress Test** (50-300 users, 15-25 minutes)
   - Beyond normal capacity
   - Find system breaking points

4. **Spike Test** (10-300 users, sudden spikes)
   - Sudden traffic increases
   - Tests auto-scaling and resilience

### User Journey Simulations

1. **New User Journey**:
   - Browse products anonymously
   - Register new account
   - Login and browse as authenticated user

2. **Returning User Journey**:
   - Login with existing account
   - Browse products with filters
   - Access profile multiple times

3. **Product Browsing**:
   - Search and filter products
   - View product details
   - Pagination testing

4. **Admin Operations**:
   - Product CRUD operations
   - Administrative access patterns

## Performance Thresholds

### Response Time Targets

- **Health Check**: < 500ms (99th percentile)
- **Authentication**: < 1500ms (95th percentile)  
- **Product Listing**: < 2000ms (95th percentile)
- **User Profile**: < 1000ms (95th percentile)
- **Product Details**: < 1000ms (95th percentile)

### Error Rate Targets

- **Normal Load**: < 5% error rate
- **Stress Test**: < 20% error rate
- **Overall Availability**: > 99.5%

### Throughput Targets

- **Minimum RPS**: 30 requests/second
- **Target RPS**: 100+ requests/second
- **Peak RPS**: 200+ requests/second

## Test Data

### Test Users

The tests use predefined test users for consistent results:
- `user1@test.com` / `TestPass123!`
- `user2@test.com` / `TestPass123!`  
- `user3@test.com` / `TestPass123!`
- `admin@test.com` / `AdminPass123!`

### Test Products

Sample products are created during tests:
- Electronics category items
- Books category items
- Various price ranges
- Different stock quantities

## Results Analysis

### CSV Output Files

Results are saved in the `results/` directory:
- `auth-test-results.csv`
- `products-test-results.csv`
- `users-test-results.csv`
- `mfa-test-results.csv`
- `load-test-results.csv`
- `stress-test-results.csv`

### Key Metrics to Monitor

1. **Response Time Distribution**:
   - Average, 95th, and 99th percentiles
   - Identify slow endpoints

2. **Error Rates**:
   - 4xx client errors
   - 5xx server errors
   - Timeout errors

3. **Throughput**:
   - Requests per second
   - Data transfer rates

4. **System Resources** (monitor separately):
   - CPU utilization
   - Memory usage
   - Database connections
   - Cache hit rates

## Troubleshooting

### Common Issues

1. **Connection Refused**:
   - Ensure API server is running
   - Check BASE_URL configuration

2. **High Error Rates**:
   - Check server logs
   - Verify database connectivity
   - Monitor system resources

3. **Timeouts**:
   - Increase timeout values in config
   - Check network connectivity
   - Monitor server performance

### Performance Tuning

1. **Database Optimization**:
   - Add appropriate indexes
   - Optimize slow queries
   - Connection pool sizing

2. **Caching**:
   - Implement Redis caching
   - CDN for static content
   - API response caching

3. **Server Configuration**:
   - Tune Fiber server settings
   - Optimize Go runtime parameters
   - Load balancer configuration

## Integration with CI/CD

### Example GitHub Actions Workflow

```yaml
name: Performance Tests
on:
  push:
    branches: [main]
  pull_request:
    branches: [main]

jobs:
  performance-test:
    runs-on: ubuntu-latest
    steps:
      - uses: actions/checkout@v2
      - name: Install k6
        run: |
          sudo apt update
          sudo apt install -y k6
      - name: Start API Server
        run: |
          # Add commands to start your API server
      - name: Run Load Tests
        run: |
          cd tests/load
          npm run test:all
      - name: Upload Results
        uses: actions/upload-artifact@v2
        with:
          name: performance-results
          path: tests/load/results/
```

## Monitoring and Alerting

### Recommended Monitoring

1. **Application Metrics**:
   - Response times by endpoint
   - Error rates
   - Request volume

2. **Infrastructure Metrics**:
   - CPU, Memory, Disk usage
   - Database performance
   - Network I/O

3. **Business Metrics**:
   - User registration rates
   - Product view counts
   - API usage patterns

### Alert Thresholds

- Response time > 2 seconds (95th percentile)
- Error rate > 5%
- CPU usage > 80%
- Memory usage > 85%
- Database connections > 80% of pool

## Best Practices

1. **Test Environment**:
   - Use production-like data volumes
   - Similar hardware specifications
   - Network conditions matching production

2. **Test Execution**:
   - Run tests during low-traffic periods
   - Coordinate with development team
   - Monitor system resources during tests

3. **Results Analysis**:
   - Compare results over time
   - Identify performance regressions
   - Document optimization efforts

4. **Continuous Improvement**:
   - Regular performance testing
   - Update tests as API evolves
   - Share results with team

## Support

For questions or issues with the load testing suite:
1. Check server logs and system resources
2. Review test configuration in `utils/config.js`
3. Verify API server is responding correctly
4. Consult k6 documentation: https://k6.io/docs/