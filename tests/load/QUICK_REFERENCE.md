# Load Testing Quick Reference

## 🚀 Quick Start Commands

```bash
# 1. Setup (one-time)
./setup.sh

# 2. Start API server (separate terminal)
cd ../.. && go run cmd/server/main.go

# 3. Run tests
./run-comprehensive-test.sh smoke    # 2-3 minutes
./run-comprehensive-test.sh load     # 10-15 minutes
./run-comprehensive-test.sh stress   # 20-30 minutes

# 4. Analyze results
python3 analyze-performance.py --latest
```

## 📊 Individual Test Commands

```bash
# Authentication tests
k6 run scripts/auth-test.js

# Product tests
k6 run scripts/products-test.js

# User tests
k6 run scripts/users-test.js

# MFA/OTP tests
k6 run scripts/mfa-test.js

# Comprehensive load test
k6 run scripts/load-test.js

# Stress test
k6 run scripts/stress-test.js

# Spike test
k6 run scripts/spike-test.js
```

## 🔧 Custom Test Parameters

```bash
# Custom virtual users and duration
k6 run --vus 50 --duration 10m scripts/load-test.js

# Different environment
BASE_URL=https://staging-api.example.com k6 run scripts/auth-test.js

# Save results to specific file
k6 run --out csv=my-test-results.csv scripts/products-test.js

# Multiple output formats
k6 run --out csv=results.csv --out json=results.json scripts/load-test.js
```

## 📈 Monitoring Commands

```bash
# Start monitoring stack
docker-compose -f docker-compose.monitoring.yml up -d

# Stop monitoring stack
docker-compose -f docker-compose.monitoring.yml down

# View monitoring dashboards
# Grafana: http://localhost:3000 (admin/admin123)
# InfluxDB: http://localhost:8086
# Prometheus: http://localhost:9090
```

## 🔍 Quick Health Checks

```bash
# API server health
curl http://localhost:8080/health

# Test specific endpoints
curl http://localhost:8080/api/v1/products
curl -X POST http://localhost:8080/api/v1/auth/login \
  -H "Content-Type: application/json" \
  -d '{"email":"user1@test.com","password":"TestPass123!"}'

# Check k6 installation
k6 version

# Check Python dependencies
python3 -c "import pandas, numpy; print('Dependencies OK')"
```

## 📊 Quick Result Analysis

```bash
# View latest results directory
ls -la results/ | tail -5

# Quick CSV analysis
cd results/comprehensive_YYYYMMDD_HHMMSS
head -20 *-results.csv

# Error rate check
python3 -c "
import pandas as pd
import glob
for file in glob.glob('*-results.csv'):
    df = pd.read_csv(file)
    if 'http_req_failed' in df.columns:
        error_rate = (df['http_req_failed'].sum() / len(df)) * 100
        print(f'{file}: {error_rate:.2f}% errors')
"

# Response time summary
python3 -c "
import pandas as pd
import glob
for file in glob.glob('*-results.csv'):
    df = pd.read_csv(file)
    if 'http_req_duration' in df.columns:
        p95 = df['http_req_duration'].quantile(0.95)
        print(f'{file}: P95 = {p95:.0f}ms')
"
```

## ⚡ Troubleshooting Commands

```bash
# Check if API server is running
curl -f http://localhost:8080/health || echo "API server not responding"

# Monitor system resources
top -p $(pgrep -f "go run cmd/server/main.go")

# Check server logs
tail -f ../../logs/server.log

# Check for errors in test results
grep -i error results/*/test-*.log

# Clean up test data
./cleanup.sh

# Reset monitoring
docker-compose -f docker-compose.monitoring.yml restart
```

## 🎯 Performance Targets Quick Reference

| Metric | Target | Critical |
|--------|--------|----------|
| **Response Time (P95)** | < 2000ms | > 5000ms |
| **Error Rate** | < 5% | > 15% |
| **Throughput** | > 30 RPS | < 10 RPS |
| **Health Check** | < 500ms | > 1000ms |

## 🔄 Test Execution Workflow

1. **Pre-flight**: `curl http://localhost:8080/health`
2. **Smoke**: `./run-comprehensive-test.sh smoke`
3. **Load**: `./run-comprehensive-test.sh load`
4. **Stress**: `./run-comprehensive-test.sh stress`
5. **Analysis**: `python3 analyze-performance.py --latest`
6. **Cleanup**: `./cleanup.sh`

## 📁 Important Files

| File | Purpose |
|------|---------|
| `TEST.md` | Detailed testing procedures |
| `README.md` | Complete documentation |
| `INSTALLATION.md` | Setup and installation guide |
| `setup.sh` | Environment setup script |
| `run-comprehensive-test.sh` | Main test runner |
| `analyze-performance.py` | Results analysis tool |
| `.env` | Environment configuration |
| `utils/config.js` | Test configuration |

## 🆘 Emergency Procedures

```bash
# Stop all running tests
pkill -f k6

# Stop API server
pkill -f "go run cmd/server/main.go"

# Clean up containers
docker-compose -f docker-compose.monitoring.yml down

# Emergency system check
free -h && df -h && ps aux | grep -E "(k6|go run)"
```

## 📞 Getting Help

1. **Check logs**: `tail -f results/*/test-*.log`
2. **Review documentation**: `less TEST.md`
3. **Check configuration**: `cat .env`
4. **Verify setup**: `./setup.sh` (safe to re-run)
5. **k6 documentation**: https://k6.io/docs/