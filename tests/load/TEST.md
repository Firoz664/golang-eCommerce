# Load Testing Execution Guide

This document provides step-by-step instructions for executing comprehensive load and performance tests on the Golang E-commerce API.

## Table of Contents

1. [Pre-Test Setup](#pre-test-setup)
2. [Test Execution Steps](#test-execution-steps)
3. [Test Scenarios](#test-scenarios)
4. [Results Analysis](#results-analysis)
5. [Performance Benchmarks](#performance-benchmarks)
6. [Troubleshooting](#troubleshooting)
7. [Best Practices](#best-practices)

## Pre-Test Setup

### Step 1: Environment Verification

Before starting any tests, verify your environment is properly configured:

```bash
# Navigate to test directory
cd /home/shams/E-DRIVE/Learning/golang/golang-ecomm/tests/load

# Check k6 installation
k6 version
# Expected output: k6 v0.46.0 or later

# Verify Python installation for analysis
python3 --version
# Expected output: Python 3.8.0 or later

# Check if API server is accessible
curl -f http://localhost:8080/health
# Expected output: {"status":"ok",...}
```

### Step 2: Initial Setup

Run the setup script to configure the testing environment:

```bash
# Make setup script executable
chmod +x setup.sh

# Run setup
./setup.sh

# Verify directory structure
ls -la
# Should show: scripts/, utils/, results/, data/, monitoring/
```

### Step 3: API Server Preparation

Ensure your API server is running and properly configured:

```bash
# Start the API server (in a separate terminal)
cd /home/shams/E-DRIVE/Learning/golang/golang-ecomm
go run cmd/server/main.go

# Verify server is responding
curl -X GET http://localhost:8080/health
curl -X GET http://localhost:8080/api/v1/products

# Check MongoDB and Redis connections
# (Verify logs show successful database connections)
```

### Step 4: Test Data Preparation

Create and verify test user accounts:

```bash
# Check test users configuration
cat utils/config.js | grep -A 10 "testUsers"

# Optionally, pre-register test users via API
curl -X POST http://localhost:8080/api/v1/auth/register \
  -H "Content-Type: application/json" \
  -d '{
    "email": "user1@test.com",
    "password": "TestPass123!",
    "first_name": "Test",
    "last_name": "User1",
    "phone": "+15551234567"
  }'
```

## Test Execution Steps

### Phase 1: Smoke Testing (2-3 minutes)

**Purpose**: Verify basic functionality and API responsiveness

```bash
# Step 1.1: Run health check validation
curl -s http://localhost:8080/health | jq .

# Step 1.2: Execute smoke tests
./run-comprehensive-test.sh smoke

# Step 1.3: Quick verification of results
ls -la results/
# Should show: comprehensive_YYYYMMDD_HHMMSS directory

# Step 1.4: Check for immediate issues
grep -i "error\|fail" results/*/smoke-*.log
```

**Expected Results:**
- All endpoints respond within 1 second
- 0% error rate
- Basic functionality confirmed

### Phase 2: Load Testing (10-15 minutes)

**Purpose**: Test system under normal expected traffic load

```bash
# Step 2.1: Start monitoring (optional)
docker-compose -f docker-compose.monitoring.yml up -d
# Wait 30 seconds for services to start

# Step 2.2: Execute load tests
./run-comprehensive-test.sh load

# Step 2.3: Monitor progress
# Open another terminal and watch system resources
top -p $(pgrep -f "go run cmd/server/main.go")

# Step 2.4: Check intermediate results
tail -f results/*/load-*.log
```

**Expected Results:**
- Response times: P95 < 2000ms
- Error rate: < 5%
- Throughput: > 30 RPS
- System stable throughout test

### Phase 3: Stress Testing (20-30 minutes)

**Purpose**: Find system breaking points and maximum capacity

```bash
# Step 3.1: Ensure system is stable before stress test
curl -f http://localhost:8080/health

# Step 3.2: Execute stress tests
./run-comprehensive-test.sh stress

# Step 3.3: Monitor system metrics closely
# Watch for:
# - CPU usage spikes
# - Memory consumption
# - Database connection pool exhaustion
# - Error rate increases

# Step 3.4: Post-stress recovery check
sleep 60  # Allow system to recover
curl -f http://localhost:8080/health
```

**Expected Results:**
- System handles load gracefully up to breaking point
- Error rate < 15% at peak load
- System recovers after test completion
- No memory leaks or resource exhaustion

### Phase 4: Spike Testing (10-15 minutes)

**Purpose**: Test system response to sudden traffic increases

```bash
# Step 4.1: Execute spike tests
./run-comprehensive-test.sh spike

# Step 4.2: Monitor response to traffic spikes
# Watch for:
# - How quickly system adapts to load changes
# - Response time spikes during traffic increases
# - Error rate during spike periods
# - Recovery time after spikes

# Step 4.3: Verify system stability
curl -f http://localhost:8080/health
```

**Expected Results:**
- System handles traffic spikes without crashing
- Response times degrade gracefully during spikes
- Quick recovery when load decreases
- No cascading failures

## Test Scenarios

### Scenario 1: Authentication Load Test

**Objective**: Test authentication endpoints under various loads

```bash
# Execute authentication-specific test
k6 run scripts/auth-test.js

# Monitor specific metrics:
# - Login response times
# - Registration success rates
# - Token refresh performance
# - Logout completion rates
```

**Test Cases:**
- New user registration flow
- Existing user login attempts
- Concurrent login sessions
- Token refresh operations
- Failed authentication attempts

### Scenario 2: Product Catalog Performance

**Objective**: Test product browsing and search functionality

```bash
# Execute product-specific test
k6 run scripts/products-test.js

# Monitor specific metrics:
# - Product list response times
# - Search query performance
# - Filter and pagination efficiency
# - Product detail page load times
```

**Test Cases:**
- Product listing with pagination
- Search functionality with various terms
- Category filtering
- Product detail retrieval
- Admin product management (if applicable)

### Scenario 3: User Profile Operations

**Objective**: Test authenticated user operations

```bash
# Execute user-specific test
k6 run scripts/users-test.js

# Monitor specific metrics:
# - Profile retrieval times
# - Session management
# - Concurrent user sessions
```

**Test Cases:**
- User profile access
- Multiple simultaneous sessions
- Session persistence
- Profile update operations

### Scenario 4: MFA and OTP Performance

**Objective**: Test security features under load

```bash
# Execute MFA/OTP test
k6 run scripts/mfa-test.js

# Monitor specific metrics:
# - MFA setup completion times
# - OTP generation and delivery
# - Verification response times
```

**Test Cases:**
- MFA setup process
- OTP generation and sending
- Code verification attempts
- Backup code functionality

### Scenario 5: Comprehensive User Journey

**Objective**: Test realistic user behavior patterns

```bash
# Execute comprehensive test
k6 run scripts/load-test.js

# Monitor overall system behavior:
# - Mixed workload performance
# - Resource utilization patterns
# - Database query efficiency
```

**Test Cases:**
- New user complete registration flow
- Returning user browsing session
- Authenticated user operations
- Mixed read/write operations

## Results Analysis

### Step 1: Automated Analysis

```bash
# Run comprehensive analysis
python3 analyze-performance.py --latest

# Generate detailed report
python3 analyze-performance.py results/comprehensive_YYYYMMDD_HHMMSS --format both
```

### Step 2: Manual Result Review

```bash
# Check CSV files for detailed metrics
cd results/comprehensive_YYYYMMDD_HHMMSS

# Response time analysis
head -20 load-comprehensive-results.csv

# Error analysis
grep -v "200" *-results.csv | head -20

# Performance trends
python3 -c "
import pandas as pd
df = pd.read_csv('load-comprehensive-results.csv')
print('Response Time Summary:')
print(df['http_req_duration'].describe())
print('\nError Rate:', (df['http_req_failed'].sum() / len(df)) * 100, '%')
"
```

### Step 3: Monitoring Dashboard Review

If monitoring is enabled:

```bash
# Access Grafana dashboard
echo "Open http://localhost:3000 in your browser"
echo "Username: admin, Password: admin123"

# View InfluxDB metrics
echo "Open http://localhost:8086 in your browser"
```

### Step 4: Performance Report Generation

```bash
# Generate comprehensive performance report
./analyze-performance.py --latest > performance-report.txt

# Create summary for stakeholders
cat > performance-summary.md << EOF
# Performance Test Summary - $(date)

## Key Findings
- Maximum sustained load: [X] concurrent users
- Average response time: [X]ms
- 95th percentile response time: [X]ms
- Error rate at peak load: [X]%
- Throughput achieved: [X] RPS

## Recommendations
- [List performance improvement recommendations]
- [Infrastructure scaling suggestions]
- [Optimization priorities]
EOF
```

## Performance Benchmarks

### Response Time Benchmarks

| Endpoint Category | Target (P95) | Acceptable (P95) | Critical (P95) |
|------------------|--------------|------------------|----------------|
| Health Check | < 100ms | < 500ms | < 1000ms |
| Authentication | < 800ms | < 1500ms | < 3000ms |
| Product List | < 1000ms | < 2000ms | < 4000ms |
| Product Detail | < 500ms | < 1000ms | < 2000ms |
| User Profile | < 500ms | < 1000ms | < 2000ms |
| Search/Filter | < 1500ms | < 3000ms | < 5000ms |

### Error Rate Benchmarks

| Load Level | Target Error Rate | Acceptable Error Rate | Critical Error Rate |
|------------|------------------|----------------------|-------------------|
| Normal Load (< 50 users) | < 0.1% | < 1% | < 5% |
| High Load (50-100 users) | < 1% | < 5% | < 10% |
| Stress Load (> 100 users) | < 5% | < 15% | < 25% |

### Throughput Benchmarks

| Metric | Minimum | Target | Excellent |
|--------|---------|--------|-----------|
| Overall RPS | 20 | 50 | 100+ |
| Authentication RPS | 5 | 15 | 30+ |
| Product Browsing RPS | 30 | 75 | 150+ |
| Concurrent Users | 20 | 50 | 100+ |

## Troubleshooting

### Common Issues and Solutions

#### Issue 1: High Response Times

**Symptoms:**
```bash
# Check for high response times
grep "http_req_duration" results/*/load-*.csv | awk -F',' '{if($X > 2000) print}'
```

**Investigation Steps:**
```bash
# Check server logs
tail -f ../../logs/server.log

# Monitor database performance
# Check MongoDB slow query log
# Monitor Redis performance

# Check system resources
top -p $(pgrep -f "go run")
```

**Common Causes & Solutions:**
- Database slow queries → Add indexes, optimize queries
- High CPU usage → Optimize code, scale horizontally
- Memory pressure → Check for memory leaks, increase memory
- Network latency → Check network configuration

#### Issue 2: High Error Rates

**Symptoms:**
```bash
# Check error rates
python3 -c "
import pandas as pd
df = pd.read_csv('results/latest/load-results.csv')
error_rate = (df['http_req_failed'].sum() / len(df)) * 100
print(f'Error rate: {error_rate:.2f}%')
"
```

**Investigation Steps:**
```bash
# Check specific error types
grep -E "4[0-9][0-9]|5[0-9][0-9]" results/*/load-*.csv

# Review server error logs
grep -i error ../../logs/server.log

# Check database connection issues
grep -i "connection" ../../logs/server.log
```

**Common Causes & Solutions:**
- Connection pool exhaustion → Increase pool size
- Database timeout → Optimize queries, increase timeout
- Rate limiting → Adjust rate limits or test parameters
- Authentication failures → Check test data validity

#### Issue 3: System Instability

**Symptoms:**
```bash
# Check if API server is responding
curl -f http://localhost:8080/health || echo "Server not responding"

# Check for memory issues
free -h
```

**Investigation Steps:**
```bash
# Monitor system resources
iostat 1 5
vmstat 1 5

# Check application logs
tail -50 ../../logs/server.log

# Monitor database status
# Check MongoDB logs
# Check Redis memory usage
```

**Common Causes & Solutions:**
- Memory leaks → Profile application, fix memory issues
- Database overload → Scale database, optimize queries
- File descriptor limits → Increase system limits
- Goroutine leaks → Profile and fix concurrent code

### Debug Mode Testing

For detailed debugging, run tests with verbose output:

```bash
# Run with debug output
k6 run --verbose scripts/load-test.js

# Enable detailed logging
K6_LOG_LEVEL=debug k6 run scripts/auth-test.js

# Monitor real-time metrics
k6 run --out csv=live-results.csv scripts/products-test.js &
tail -f live-results.csv
```

## Best Practices

### Pre-Test Checklist

- [ ] API server is running and healthy
- [ ] Database connections are stable
- [ ] Test environment matches production specifications
- [ ] Test data is prepared and validated
- [ ] Monitoring tools are configured and running
- [ ] System resources are monitored
- [ ] Test duration and load are appropriate

### During Test Execution

- [ ] Monitor system resources continuously
- [ ] Watch for error patterns or anomalies
- [ ] Check database performance metrics
- [ ] Verify network connectivity remains stable
- [ ] Document any issues or unusual behaviors
- [ ] Be prepared to stop tests if system becomes unstable

### Post-Test Activities

- [ ] Allow system recovery time between tests
- [ ] Analyze results thoroughly
- [ ] Document findings and recommendations
- [ ] Clean up test data if necessary
- [ ] Archive test results for trend analysis
- [ ] Plan performance optimization based on results

### Test Environment Management

```bash
# Clean up test data between runs
./cleanup.sh

# Reset system state
# Restart API server if needed
# Clear Redis cache if applicable
# Reset database to known state

# Verify clean state
curl http://localhost:8080/health
```

### Results Archiving

```bash
# Archive test results with descriptive names
TIMESTAMP=$(date +"%Y%m%d_%H%M%S")
mv results/comprehensive_* results/archived/
cp results/latest/* results/baseline_${TIMESTAMP}/

# Create performance baseline
python3 analyze-performance.py results/baseline_${TIMESTAMP} > baseline-report.txt
```

### Continuous Improvement

1. **Establish Baselines**: Use initial test results as performance baselines
2. **Regular Testing**: Schedule weekly/monthly performance tests
3. **Trend Analysis**: Track performance changes over time
4. **Optimization Cycles**: Identify and fix performance bottlenecks
5. **Capacity Planning**: Use results for infrastructure scaling decisions

## Test Scheduling

### Daily Smoke Tests
```bash
# Add to cron for daily execution
0 2 * * * cd /path/to/tests/load && ./run-comprehensive-test.sh smoke
```

### Weekly Load Tests
```bash
# Weekly comprehensive testing
0 1 * * 0 cd /path/to/tests/load && ./run-comprehensive-test.sh load
```

### Monthly Stress Tests
```bash
# Monthly stress testing
0 0 1 * * cd /path/to/tests/load && ./run-comprehensive-test.sh stress
```

This comprehensive testing guide ensures systematic and thorough performance testing of your Golang e-commerce API. Follow these steps to establish reliable performance baselines, identify bottlenecks, and maintain optimal system performance.