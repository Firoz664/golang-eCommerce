#!/bin/bash

# Setup script for load testing environment
set -e

echo "=== Setting up Load Testing Environment ==="

# Colors for output
RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
NC='\033[0m' # No Color

# Function to print colored output
print_status() {
    echo -e "${GREEN}[INFO]${NC} $1"
}

print_warning() {
    echo -e "${YELLOW}[WARNING]${NC} $1"
}

print_error() {
    echo -e "${RED}[ERROR]${NC} $1"
}

# Check if k6 is installed
check_k6() {
    print_status "Checking k6 installation..."
    if command -v k6 &> /dev/null; then
        K6_VERSION=$(k6 version | head -n1)
        print_status "k6 is installed: $K6_VERSION"
    else
        print_error "k6 is not installed. Please install k6 first:"
        echo "  - Linux: sudo apt update && sudo apt install -y k6"
        echo "  - macOS: brew install k6"
        echo "  - Windows: choco install k6"
        echo "  - Or visit: https://k6.io/docs/getting-started/installation/"
        exit 1
    fi
}

# Create necessary directories
create_directories() {
    print_status "Creating directories..."
    mkdir -p results
    mkdir -p data
    mkdir -p logs
    print_status "Directories created successfully"
}

# Check if API server is running
check_api_server() {
    print_status "Checking API server availability..."
    
    BASE_URL=${BASE_URL:-"http://localhost:8080"}
    
    if curl -s --connect-timeout 5 "$BASE_URL/health" > /dev/null 2>&1; then
        print_status "API server is running at $BASE_URL"
    else
        print_warning "API server is not responding at $BASE_URL"
        print_warning "Please ensure the API server is running before executing tests"
        print_warning "You can start it with: cd ../.. && go run cmd/server/main.go"
    fi
}

# Install npm dependencies (if needed)
install_dependencies() {
    print_status "Installing dependencies..."
    if [ -f "package.json" ]; then
        if command -v npm &> /dev/null; then
            npm install
            print_status "npm dependencies installed"
        else
            print_warning "npm not found, skipping npm dependencies"
        fi
    fi
}

# Generate test data file
generate_test_data() {
    print_status "Generating test data..."
    
    cat > data/test-users.json << EOF
{
  "users": [
    {
      "email": "user1@test.com",
      "password": "TestPass123!",
      "firstName": "John",
      "lastName": "Doe",
      "phone": "+15551234567"
    },
    {
      "email": "user2@test.com", 
      "password": "TestPass123!",
      "firstName": "Jane",
      "lastName": "Smith",
      "phone": "+15551234568"
    },
    {
      "email": "user3@test.com",
      "password": "TestPass123!", 
      "firstName": "Bob",
      "lastName": "Johnson",
      "phone": "+15551234569"
    },
    {
      "email": "admin@test.com",
      "password": "AdminPass123!",
      "firstName": "Admin",
      "lastName": "User",
      "phone": "+15551234570"
    }
  ]
}
EOF

    print_status "Test data file created: data/test-users.json"
}

# Create environment configuration
create_env_config() {
    print_status "Creating environment configuration..."
    
    if [ ! -f ".env" ]; then
        cat > .env << EOF
# Load Testing Environment Configuration
BASE_URL=http://localhost:8080
API_VERSION=/api/v1

# Test Configuration
DEFAULT_VUS=10
DEFAULT_DURATION=5m

# Thresholds
MAX_RESPONSE_TIME=3000
MAX_ERROR_RATE=0.05
MIN_THROUGHPUT=30

# Database Configuration (for cleanup scripts)
MONGO_URL=mongodb://localhost:27017
MONGO_DB=ecommerce_test
REDIS_URL=redis://localhost:6379

# Test Data
TEST_USER_COUNT=100
TEST_PRODUCT_COUNT=50

# Reporting
ENABLE_CSV_OUTPUT=true
ENABLE_JSON_OUTPUT=false
ENABLE_INFLUXDB=false
EOF
        print_status "Environment configuration created: .env"
    else
        print_status "Environment configuration already exists: .env"
    fi
}

# Create test runner script
create_test_runner() {
    print_status "Creating test runner script..."
    
    cat > run-tests.sh << 'EOF'
#!/bin/bash

# Load testing execution script
set -e

# Load environment variables
if [ -f .env ]; then
    source .env
fi

# Default values
BASE_URL=${BASE_URL:-"http://localhost:8080"}
TEST_TYPE=${1:-"load"}

echo "=== Starting Load Tests ==="
echo "Target URL: $BASE_URL"
echo "Test Type: $TEST_TYPE"
echo "Timestamp: $(date)"

# Create timestamped results directory
TIMESTAMP=$(date +"%Y%m%d_%H%M%S")
RESULTS_DIR="results/${TEST_TYPE}_${TIMESTAMP}"
mkdir -p "$RESULTS_DIR"

# Function to run test with proper output
run_test() {
    local test_name=$1
    local script_path=$2
    local output_file="${RESULTS_DIR}/${test_name}-results.csv"
    
    echo "Running $test_name test..."
    BASE_URL="$BASE_URL" k6 run \
        --out "csv=${output_file}" \
        "$script_path"
    
    echo "$test_name test completed. Results: $output_file"
}

# Execute tests based on type
case $TEST_TYPE in
    "smoke")
        echo "Running smoke tests..."
        run_test "auth" "scripts/auth-test.js"
        ;;
    "load")
        echo "Running comprehensive load test..."
        run_test "load" "scripts/load-test.js"
        ;;
    "stress")
        echo "Running stress test..."
        run_test "stress" "scripts/stress-test.js"
        ;;
    "spike")
        echo "Running spike test..."
        run_test "spike" "scripts/spike-test.js"
        ;;
    "all")
        echo "Running all endpoint tests..."
        run_test "auth" "scripts/auth-test.js"
        run_test "products" "scripts/products-test.js"
        run_test "users" "scripts/users-test.js"
        run_test "mfa" "scripts/mfa-test.js"
        ;;
    *)
        echo "Usage: $0 [smoke|load|stress|spike|all]"
        echo "Default: load"
        exit 1
        ;;
esac

echo "=== Load Testing Completed ==="
echo "Results directory: $RESULTS_DIR"
echo "Check the CSV files for detailed metrics"
EOF

    chmod +x run-tests.sh
    print_status "Test runner script created: run-tests.sh"
}

# Create cleanup script
create_cleanup_script() {
    print_status "Creating cleanup script..."
    
    cat > cleanup.sh << 'EOF'
#!/bin/bash

# Cleanup script for test data
set -e

echo "=== Cleaning up test data ==="

# Load environment variables
if [ -f .env ]; then
    source .env
fi

MONGO_URL=${MONGO_URL:-"mongodb://localhost:27017"}
MONGO_DB=${MONGO_DB:-"ecommerce_test"}

echo "Cleaning up test users and products..."

# Note: Add actual cleanup commands based on your database structure
# Example MongoDB cleanup commands:
# mongo "$MONGO_URL/$MONGO_DB" --eval "db.users.deleteMany({email: /test\.com$/})"
# mongo "$MONGO_URL/$MONGO_DB" --eval "db.products.deleteMany({name: /Test Product/})"

echo "Cleaning up old result files (keeping last 10)..."
cd results
ls -t | tail -n +11 | xargs -r rm -rf

echo "Cleanup completed"
EOF

    chmod +x cleanup.sh
    print_status "Cleanup script created: cleanup.sh"
}

# Create results analysis script
create_analysis_script() {
    print_status "Creating results analysis script..."
    
    cat > analyze-results.py << 'EOF'
#!/usr/bin/env python3

import os
import pandas as pd
import glob
import sys
from datetime import datetime

def analyze_results(results_dir):
    """Analyze k6 test results from CSV files"""
    
    print(f"=== Analyzing results from {results_dir} ===")
    
    csv_files = glob.glob(os.path.join(results_dir, "*.csv"))
    
    if not csv_files:
        print("No CSV files found in results directory")
        return
    
    for csv_file in csv_files:
        print(f"\n--- Analysis for {os.path.basename(csv_file)} ---")
        
        try:
            df = pd.read_csv(csv_file)
            
            # Basic statistics
            if 'http_req_duration' in df.columns:
                duration_stats = df['http_req_duration'].describe()
                print("Response Time Statistics (ms):")
                print(f"  Mean: {duration_stats['mean']:.2f}")
                print(f"  Median: {duration_stats['50%']:.2f}")
                print(f"  95th percentile: {duration_stats['95%']:.2f}")
                print(f"  99th percentile: {duration_stats['99%']:.2f}")
            
            # Error analysis
            if 'http_req_failed' in df.columns:
                error_rate = df['http_req_failed'].mean() * 100
                print(f"Error Rate: {error_rate:.2f}%")
            
            # Throughput
            if 'timestamp' in df.columns:
                test_duration = (pd.to_datetime(df['timestamp'].max()) - 
                               pd.to_datetime(df['timestamp'].min())).total_seconds()
                total_requests = len(df)
                throughput = total_requests / test_duration
                print(f"Average Throughput: {throughput:.2f} requests/second")
            
        except Exception as e:
            print(f"Error analyzing {csv_file}: {e}")

if __name__ == "__main__":
    if len(sys.argv) > 1:
        results_dir = sys.argv[1]
    else:
        # Find the most recent results directory
        results_dirs = glob.glob("results/*")
        if results_dirs:
            results_dir = max(results_dirs, key=os.path.getctime)
        else:
            print("No results directories found")
            sys.exit(1)
    
    analyze_results(results_dir)
EOF

    chmod +x analyze-results.py
    print_status "Results analysis script created: analyze-results.py"
}

# Main setup function
main() {
    echo "Load Testing Setup for Golang E-commerce API"
    echo "============================================"
    
    check_k6
    create_directories
    install_dependencies
    check_api_server
    generate_test_data
    create_env_config
    create_test_runner
    create_cleanup_script
    create_analysis_script
    
    echo ""
    print_status "=== Setup completed successfully! ==="
    echo ""
    echo "Next steps:"
    echo "1. Start your API server: cd ../.. && go run cmd/server/main.go"
    echo "2. Run load tests: ./run-tests.sh load"
    echo "3. Analyze results: python3 analyze-results.py"
    echo ""
    echo "Available test types:"
    echo "  - smoke: Quick functionality test"
    echo "  - load: Comprehensive load test"
    echo "  - stress: High load stress test"
    echo "  - spike: Sudden traffic spike test"
    echo "  - all: All endpoint-specific tests"
    echo ""
    echo "For more information, see README.md"
}

# Run main function
main "$@"
EOF