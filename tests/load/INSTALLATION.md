# Load Testing Setup and Installation Guide

This guide will help you set up and run comprehensive load and performance tests for the Golang E-commerce API.

## Quick Start

```bash
# 1. Navigate to the load testing directory
cd tests/load

# 2. Run the setup script
./setup.sh

# 3. Start your API server (in another terminal)
cd ../.. && go run cmd/server/main.go

# 4. Run comprehensive tests
./run-comprehensive-test.sh

# 5. Analyze results
python3 analyze-performance.py --latest
```

## Detailed Installation

### Prerequisites

1. **k6 Load Testing Tool**
   ```bash
   # Linux (Ubuntu/Debian)
   sudo gpg -k
   sudo gpg --no-default-keyring --keyring /usr/share/keyrings/k6-archive-keyring.gpg --keyserver hkp://keyserver.ubuntu.com:80 --recv-keys C5AD17C747E3415A3642D57D77C6C491D6AC1D69
   echo "deb [signed-by=/usr/share/keyrings/k6-archive-keyring.gpg] https://dl.k6.io/deb stable main" | sudo tee /etc/apt/sources.list.d/k6.list
   sudo apt-get update
   sudo apt-get install k6
   
   # macOS (Homebrew)
   brew install k6
   
   # Windows (Chocolatey)
   choco install k6
   
   # Alternative: Download binary from https://k6.io/docs/getting-started/installation/
   ```

2. **Python 3.8+ (for analysis scripts)**
   ```bash
   # Install Python dependencies
   pip3 install pandas numpy matplotlib seaborn
   ```

3. **Docker (optional, for monitoring)**
   ```bash
   # Linux
   sudo apt-get install docker.io docker-compose
   
   # macOS
   brew install docker docker-compose
   
   # Windows: Download Docker Desktop
   ```

4. **Node.js/npm (optional, for package management)**
   ```bash
   # Linux
   sudo apt-get install nodejs npm
   
   # macOS
   brew install node
   ```

### Setup Steps

1. **Initialize the testing environment:**
   ```bash
   cd tests/load
   ./setup.sh
   ```

2. **Verify k6 installation:**
   ```bash
   k6 version
   ```

3. **Start monitoring stack (optional):**
   ```bash
   docker-compose -f docker-compose.monitoring.yml up -d
   ```

4. **Configure environment variables:**
   ```bash
   # Edit .env file
   nano .env
   
   # Set your API URL
   BASE_URL=http://localhost:8080
   ```

## Running Tests

### Individual Endpoint Tests

```bash
# Authentication endpoints
k6 run scripts/auth-test.js

# Product endpoints
k6 run scripts/products-test.js

# User endpoints
k6 run scripts/users-test.js

# MFA/OTP endpoints
k6 run scripts/mfa-test.js
```

### Comprehensive Test Suites

```bash
# Quick smoke test (2-3 minutes)
./run-comprehensive-test.sh smoke

# Normal load test (10-15 minutes)
./run-comprehensive-test.sh load

# Stress test (20-30 minutes)
./run-comprehensive-test.sh stress

# Traffic spike test (10-15 minutes)
./run-comprehensive-test.sh spike

# Full comprehensive test suite (45-60 minutes)
./run-comprehensive-test.sh full
```

### Custom Test Execution

```bash
# Custom virtual users and duration
k6 run --vus 50 --duration 10m scripts/load-test.js

# With custom environment
BASE_URL=https://staging-api.example.com k6 run scripts/load-test.js

# With detailed CSV output
k6 run --out csv=my-results.csv scripts/auth-test.js

# With InfluxDB output (requires monitoring stack)
k6 run --out influxdb=http://localhost:8086/k6-metrics scripts/load-test.js
```

## Test Configuration

### Environment Variables

Create or modify `.env` file:

```bash
# API Configuration
BASE_URL=http://localhost:8080
API_VERSION=/api/v1

# Test Parameters
DEFAULT_VUS=10
DEFAULT_DURATION=5m

# Performance Thresholds
MAX_RESPONSE_TIME=3000    # milliseconds
MAX_ERROR_RATE=0.05       # 5%
MIN_THROUGHPUT=30         # requests per second

# Monitoring
ENABLE_MONITORING=false
ENABLE_CSV_OUTPUT=true
```

### Test Scenarios

Modify `utils/config.js` to customize:

```javascript
// Test user accounts
testUsers: [
  { email: 'user1@test.com', password: 'TestPass123!' },
  // Add more test users
],

// Performance thresholds
thresholds: {
  http_req_duration: ['p(95)<2000'],
  http_req_failed: ['rate<0.1'],
  http_reqs: ['rate>10'],
}
```

## Results Analysis

### Automated Analysis

```bash
# Analyze latest results
python3 analyze-performance.py --latest

# Analyze specific directory
python3 analyze-performance.py results/comprehensive_20231201_143022

# Generate JSON report only
python3 analyze-performance.py --format json results/my-test-results
```

### Manual Analysis

```bash
# View CSV files
cd results/comprehensive_20231201_143022
head -n 20 load-comprehensive-results.csv

# Import into spreadsheet
# Files: auth-results.csv, products-results.csv, etc.
```

### Monitoring Dashboard

If monitoring is enabled:

1. **Grafana Dashboard**: http://localhost:3000
   - Username: admin
   - Password: admin123

2. **InfluxDB**: http://localhost:8086
   - Organization: k6-testing
   - Bucket: k6-metrics

3. **Prometheus**: http://localhost:9090

## Performance Targets

### Response Time Targets

| Endpoint Type | P95 Target | P99 Target | Notes |
|---------------|------------|------------|-------|
| Health Check | 500ms | 1000ms | Critical monitoring endpoint |
| Authentication | 1500ms | 3000ms | Includes password hashing |
| Product List | 2000ms | 4000ms | May include database queries |
| Product Detail | 1000ms | 2000ms | Single record retrieval |
| User Profile | 1000ms | 2000ms | Authenticated endpoint |

### Error Rate Targets

- **Normal Load**: < 1% error rate
- **High Load**: < 5% error rate
- **Stress Test**: < 15% error rate (acceptable degradation)

### Throughput Targets

- **Minimum**: 30 requests/second
- **Target**: 100 requests/second
- **Peak**: 200+ requests/second

## Troubleshooting

### Common Issues

1. **"k6: command not found"**
   ```bash
   # Verify installation
   which k6
   # Reinstall if necessary
   ```

2. **"Connection refused" errors**
   ```bash
   # Check if API server is running
   curl http://localhost:8080/health
   
   # Check correct port/URL
   echo $BASE_URL
   ```

3. **High error rates**
   ```bash
   # Check server logs
   # Monitor system resources (CPU, memory)
   # Verify database connectivity
   ```

4. **Python analysis script fails**
   ```bash
   # Install required packages
   pip3 install pandas numpy matplotlib seaborn
   
   # Check Python version
   python3 --version
   ```

### Performance Issues

1. **High response times**
   - Check database indexes
   - Monitor server CPU/memory
   - Review slow query logs
   - Check network latency

2. **Memory leaks**
   - Monitor memory usage during tests
   - Check for goroutine leaks
   - Review connection pooling

3. **Database bottlenecks**
   - Monitor database performance
   - Check connection pool settings
   - Review query optimization

## Integration with CI/CD

### GitHub Actions Example

```yaml
name: Performance Tests
on:
  schedule:
    - cron: '0 2 * * *'  # Daily at 2 AM
  workflow_dispatch:

jobs:
  performance-test:
    runs-on: ubuntu-latest
    services:
      mongodb:
        image: mongo:5.0
        ports:
          - 27017:27017
      redis:
        image: redis:7.0
        ports:
          - 6379:6379
    
    steps:
      - uses: actions/checkout@v3
      
      - name: Setup Go
        uses: actions/setup-go@v3
        with:
          go-version: '1.21'
      
      - name: Install k6
        run: |
          sudo gpg --no-default-keyring --keyring /usr/share/keyrings/k6-archive-keyring.gpg --keyserver hkp://keyserver.ubuntu.com:80 --recv-keys C5AD17C747E3415A3642D57D77C6C491D6AC1D69
          echo "deb [signed-by=/usr/share/keyrings/k6-archive-keyring.gpg] https://dl.k6.io/deb stable main" | sudo tee /etc/apt/sources.list.d/k6.list
          sudo apt-get update
          sudo apt-get install k6
      
      - name: Start API Server
        run: |
          cd ../..
          go run cmd/server/main.go &
          sleep 10
      
      - name: Run Load Tests
        run: |
          cd tests/load
          ./run-comprehensive-test.sh smoke
      
      - name: Analyze Results
        run: |
          cd tests/load
          python3 analyze-performance.py --latest
      
      - name: Upload Results
        uses: actions/upload-artifact@v3
        with:
          name: performance-results
          path: tests/load/results/
```

## Best Practices

### Test Environment

1. **Use production-like data volumes**
   - Similar database size
   - Realistic user accounts
   - Representative product catalog

2. **Hardware specifications**
   - Similar CPU/memory to production
   - Network conditions
   - Database configuration

### Test Execution

1. **Timing**
   - Run during low-traffic periods
   - Coordinate with development team
   - Document test schedules

2. **Monitoring**
   - Watch system resources during tests
   - Monitor application logs
   - Check database performance

3. **Test isolation**
   - Use separate test database
   - Clean up test data between runs
   - Avoid affecting production

### Results Analysis

1. **Trend analysis**
   - Compare results over time
   - Track performance regressions
   - Monitor improvement trends

2. **Baseline establishment**
   - Define performance baselines
   - Set alert thresholds
   - Regular performance reviews

## Support and Maintenance

### Regular Tasks

1. **Weekly**
   - Run smoke tests after deployments
   - Review performance trends
   - Update test data as needed

2. **Monthly**
   - Run full comprehensive tests
   - Analyze capacity planning
   - Review and update thresholds

3. **Quarterly**
   - Review test scenarios
   - Update load patterns
   - Performance optimization planning

### Getting Help

1. **Documentation**: Check README.md for detailed usage
2. **k6 Documentation**: https://k6.io/docs/
3. **Issue Tracking**: Use project issue tracker for bugs
4. **Performance Monitoring**: Set up alerts for production

## Advanced Configuration

### Custom Test Scenarios

Create new test files in `scripts/` directory:

```javascript
// scripts/custom-test.js
import { config } from '../utils/config.js';
import { loginUser, getProducts } from '../utils/helpers.js';

export const options = {
  stages: [
    { duration: '5m', target: 100 },
  ],
  thresholds: config.thresholds,
};

export default function () {
  // Your custom test logic
}
```

### Extended Monitoring

1. **Application Performance Monitoring (APM)**
   - Integrate with New Relic, Datadog, etc.
   - Monitor business metrics
   - Track user experience

2. **Infrastructure Monitoring**
   - CPU, memory, disk usage
   - Database performance
   - Network metrics

3. **Business Metrics**
   - User registration rates
   - Product view/purchase rates
   - Revenue impact

This completes the comprehensive load testing setup for your Golang E-commerce API. The framework provides scalable, maintainable performance testing with detailed analysis and monitoring capabilities.