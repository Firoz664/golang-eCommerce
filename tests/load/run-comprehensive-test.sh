#!/bin/bash

# Comprehensive load testing execution script
set -e

# Colors for output
RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
BLUE='\033[0;34m'
PURPLE='\033[0;35m'
CYAN='\033[0;36m'
NC='\033[0m' # No Color

# Function to print colored output
print_header() {
    echo -e "${PURPLE}=== $1 ===${NC}"
}

print_info() {
    echo -e "${CYAN}[INFO]${NC} $1"
}

print_success() {
    echo -e "${GREEN}[SUCCESS]${NC} $1"
}

print_warning() {
    echo -e "${YELLOW}[WARNING]${NC} $1"
}

print_error() {
    echo -e "${RED}[ERROR]${NC} $1"
}

# Load environment variables
if [ -f .env ]; then
    source .env
    print_info "Loaded environment configuration from .env"
fi

# Default configuration
BASE_URL=${BASE_URL:-"http://localhost:8080"}
RESULTS_BASE_DIR=${RESULTS_BASE_DIR:-"results"}
ENABLE_MONITORING=${ENABLE_MONITORING:-false}
TEST_SUITE=${1:-"full"}

# Create timestamped results directory
TIMESTAMP=$(date +"%Y%m%d_%H%M%S")
RESULTS_DIR="${RESULTS_BASE_DIR}/comprehensive_${TIMESTAMP}"
mkdir -p "$RESULTS_DIR"

print_header "Comprehensive Load Testing Suite"
echo "Target URL: $BASE_URL"
echo "Test Suite: $TEST_SUITE"
echo "Results Directory: $RESULTS_DIR"
echo "Start Time: $(date)"
echo ""

# Pre-flight checks
preflight_checks() {
    print_header "Pre-flight Checks"
    
    # Check k6 installation
    if ! command -v k6 &> /dev/null; then
        print_error "k6 is not installed. Please install k6 first."
        exit 1
    fi
    print_success "k6 is available: $(k6 version | head -n1)"
    
    # Check API server availability
    print_info "Checking API server availability..."
    if curl -s --connect-timeout 10 "$BASE_URL/health" > /dev/null 2>&1; then
        print_success "API server is responding at $BASE_URL"
    else
        print_error "API server is not responding at $BASE_URL"
        print_error "Please ensure the API server is running before continuing"
        exit 1
    fi
    
    # Check monitoring setup
    if [ "$ENABLE_MONITORING" = "true" ]; then
        print_info "Checking monitoring stack..."
        if docker-compose -f docker-compose.monitoring.yml ps | grep -q "Up"; then
            print_success "Monitoring stack is running"
        else
            print_warning "Monitoring stack is not running. Starting it..."
            docker-compose -f docker-compose.monitoring.yml up -d
            sleep 10
        fi
    fi
    
    echo ""
}

# Function to run individual test
run_test() {
    local test_name=$1
    local script_path=$2
    local description=$3
    local extra_args=${4:-""}
    
    print_info "Starting $test_name test: $description"
    
    local output_file="${RESULTS_DIR}/${test_name}-results.csv"
    local log_file="${RESULTS_DIR}/${test_name}-test.log"
    
    # Prepare k6 command
    local k6_cmd="k6 run --out csv=${output_file}"
    
    # Add InfluxDB output if monitoring is enabled
    if [ "$ENABLE_MONITORING" = "true" ]; then
        k6_cmd="$k6_cmd --out influxdb=http://localhost:8086/k6-metrics"
    fi
    
    # Add extra arguments
    if [ -n "$extra_args" ]; then
        k6_cmd="$k6_cmd $extra_args"
    fi
    
    k6_cmd="$k6_cmd $script_path"
    
    # Execute test
    echo "Command: $k6_cmd" > "$log_file"
    echo "Start Time: $(date)" >> "$log_file"
    
    if BASE_URL="$BASE_URL" eval $k6_cmd >> "$log_file" 2>&1; then
        print_success "$test_name test completed successfully"
        echo "End Time: $(date)" >> "$log_file"
        echo "Status: SUCCESS" >> "$log_file"
    else
        print_error "$test_name test failed"
        echo "End Time: $(date)" >> "$log_file"
        echo "Status: FAILED" >> "$log_file"
        return 1
    fi
    
    # Brief pause between tests
    sleep 5
}

# Function to run smoke tests
run_smoke_tests() {
    print_header "Smoke Tests - Quick Functionality Check"
    
    # Health check test
    print_info "Running health check validation..."
    curl -s "$BASE_URL/health" | jq . || print_warning "Health endpoint response not in JSON format"
    
    # Quick endpoint tests with minimal load
    run_test "smoke-auth" "scripts/auth-test.js" "Authentication endpoints smoke test" "--vus 1 --duration 30s"
    run_test "smoke-products" "scripts/products-test.js" "Products endpoints smoke test" "--vus 1 --duration 30s" 
    run_test "smoke-users" "scripts/users-test.js" "Users endpoints smoke test" "--vus 1 --duration 30s"
}

# Function to run load tests
run_load_tests() {
    print_header "Load Tests - Normal Expected Traffic"
    
    run_test "load-auth" "scripts/auth-test.js" "Authentication under normal load"
    run_test "load-products" "scripts/products-test.js" "Product browsing under normal load"
    run_test "load-users" "scripts/users-test.js" "User operations under normal load"
    run_test "load-mfa" "scripts/mfa-test.js" "MFA/OTP operations under normal load"
    
    # Comprehensive mixed load test
    run_test "load-comprehensive" "scripts/load-test.js" "Comprehensive realistic user journeys"
}

# Function to run stress tests
run_stress_tests() {
    print_header "Stress Tests - Beyond Normal Capacity"
    
    print_warning "Starting stress tests - these will push the system to its limits"
    
    run_test "stress-comprehensive" "scripts/stress-test.js" "High load stress test across all endpoints"
    
    # Allow system to recover
    print_info "Allowing system recovery time..."
    sleep 30
    
    # Post-stress health check
    print_info "Post-stress health check..."
    if curl -s --connect-timeout 10 "$BASE_URL/health" > /dev/null 2>&1; then
        print_success "System recovered successfully from stress test"
    else
        print_warning "System may still be recovering from stress test"
    fi
}

# Function to run spike tests
run_spike_tests() {
    print_header "Spike Tests - Sudden Traffic Increases"
    
    print_warning "Starting spike tests - simulating sudden traffic spikes"
    
    run_test "spike-traffic" "scripts/spike-test.js" "Sudden traffic spike simulation"
    
    # Recovery check
    sleep 15
    print_info "Post-spike health check..."
    curl -s "$BASE_URL/health" > /dev/null && print_success "System handling spikes well" || print_warning "System recovering from spike"
}

# Function to generate summary report
generate_summary() {
    print_header "Generating Test Summary"
    
    local summary_file="${RESULTS_DIR}/test-summary.md"
    
    cat > "$summary_file" << EOF
# Load Testing Summary Report

**Test Execution:** $(date)  
**Target System:** $BASE_URL  
**Test Suite:** $TEST_SUITE  
**Results Directory:** $RESULTS_DIR  

## Test Overview

EOF
    
    # Count test results
    local total_tests=$(find "$RESULTS_DIR" -name "*.csv" | wc -l)
    local failed_tests=$(grep -l "Status: FAILED" "$RESULTS_DIR"/*.log 2>/dev/null | wc -l)
    local passed_tests=$((total_tests - failed_tests))
    
    cat >> "$summary_file" << EOF
- **Total Tests:** $total_tests
- **Passed:** $passed_tests
- **Failed:** $failed_tests
- **Success Rate:** $(( passed_tests * 100 / total_tests ))%

## Individual Test Results

EOF
    
    # Add individual test summaries
    for log_file in "$RESULTS_DIR"/*.log; do
        if [ -f "$log_file" ]; then
            local test_name=$(basename "$log_file" .log)
            local status=$(grep "Status:" "$log_file" | cut -d' ' -f2)
            local start_time=$(grep "Start Time:" "$log_file" | cut -d' ' -f3-)
            local end_time=$(grep "End Time:" "$log_file" | cut -d' ' -f3-)
            
            cat >> "$summary_file" << EOF
### $test_name
- **Status:** $status
- **Start:** $start_time
- **End:** $end_time
- **Log:** $log_file
- **Results:** ${log_file/.log/-results.csv}

EOF
        fi
    done
    
    cat >> "$summary_file" << EOF
## Next Steps

1. **Analyze detailed results:** Review individual CSV files for specific metrics
2. **Performance tuning:** Focus on endpoints with high response times or error rates
3. **Monitoring:** Set up continuous monitoring based on baseline metrics established
4. **Capacity planning:** Use results to determine scaling requirements

## Files Generated

EOF
    
    # List all generated files
    find "$RESULTS_DIR" -type f | while read file; do
        echo "- $(basename "$file")" >> "$summary_file"
    done
    
    print_success "Summary report generated: $summary_file"
    
    # Display quick summary on console
    echo ""
    print_header "Quick Summary"
    echo "Total Tests: $total_tests"
    echo "Passed: $passed_tests"
    echo "Failed: $failed_tests"
    if [ $failed_tests -gt 0 ]; then
        print_warning "Some tests failed. Check individual log files for details."
    else
        print_success "All tests passed successfully!"
    fi
}

# Function to show analysis recommendations
show_recommendations() {
    print_header "Analysis Recommendations"
    
    echo "To analyze your results further:"
    echo ""
    echo "1. **View detailed metrics:**"
    echo "   python3 analyze-results.py $RESULTS_DIR"
    echo ""
    echo "2. **Open monitoring dashboard (if enabled):**"
    echo "   http://localhost:3000 (Grafana - admin/admin123)"
    echo ""
    echo "3. **CSV analysis:**"
    echo "   Import CSV files into your preferred analysis tool"
    echo "   Focus on: response times, error rates, throughput"
    echo ""
    echo "4. **Performance thresholds to check:**"
    echo "   - Response time p95 < 2000ms"
    echo "   - Error rate < 5%"
    echo "   - Throughput > 30 RPS"
    echo ""
    echo "5. **Next steps based on results:**"
    echo "   - Optimize slow endpoints"
    echo "   - Scale infrastructure if needed"
    echo "   - Set up monitoring alerts"
    echo "   - Plan capacity for expected growth"
}

# Main execution function
main() {
    preflight_checks
    
    case $TEST_SUITE in
        "smoke")
            run_smoke_tests
            ;;
        "load")
            run_load_tests
            ;;
        "stress")
            run_stress_tests
            ;;
        "spike")
            run_spike_tests
            ;;
        "quick")
            run_smoke_tests
            run_test "quick-load" "scripts/load-test.js" "Quick load test" "--vus 20 --duration 2m"
            ;;
        "full"|*)
            run_smoke_tests
            run_load_tests
            run_stress_tests
            run_spike_tests
            ;;
    esac
    
    generate_summary
    show_recommendations
    
    print_header "Load Testing Completed"
    print_success "All results saved to: $RESULTS_DIR"
    echo "Test completed at: $(date)"
}

# Help function
show_help() {
    echo "Usage: $0 [TEST_SUITE]"
    echo ""
    echo "Available test suites:"
    echo "  smoke  - Quick functionality tests (1-2 minutes)"
    echo "  load   - Normal load tests (10-15 minutes)"
    echo "  stress - High load stress tests (15-25 minutes)" 
    echo "  spike  - Traffic spike tests (10-15 minutes)"
    echo "  quick  - Smoke + quick load test (5 minutes)"
    echo "  full   - All test suites (45-60 minutes) [default]"
    echo ""
    echo "Environment variables:"
    echo "  BASE_URL - Target API URL (default: http://localhost:8080)"
    echo "  ENABLE_MONITORING - Enable InfluxDB/Grafana (default: false)"
    echo ""
    echo "Examples:"
    echo "  $0 smoke                    # Quick functionality check"
    echo "  $0 load                     # Normal load testing"
    echo "  BASE_URL=https://api.example.com $0 full    # Test remote API"
    echo "  ENABLE_MONITORING=true $0 stress            # Stress test with monitoring"
}

# Handle command line arguments
if [ "$1" = "-h" ] || [ "$1" = "--help" ]; then
    show_help
    exit 0
fi

# Execute main function
main "$@"