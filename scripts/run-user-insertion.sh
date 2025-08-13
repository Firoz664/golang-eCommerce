#!/bin/bash

# Bulk User Insertion Script Runner
# This script provides a convenient way to insert bulk users into MongoDB

set -e

# Colors for output
RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
BLUE='\033[0;34m'
PURPLE='\033[0;35m'
CYAN='\033[0;36m'
NC='\033[0m' # No Color

# Default configuration
DEFAULT_USERS=100000
DEFAULT_BATCH_SIZE=1000
DEFAULT_CONCURRENCY=10
DEFAULT_DB_NAME="ecommerce"
DEFAULT_MONGO_URI="mongodb://localhost:27017"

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

# Function to show help
show_help() {
    cat << EOF
Bulk User Insertion Script Runner

USAGE:
    $0 [OPTIONS] [COMMAND]

COMMANDS:
    node        Use Node.js script (default, faster)
    go          Use Go script (requires Go compilation)
    python      Use Python script (requires Python dependencies)

OPTIONS:
    -u, --users NUMBER      Number of users to insert (default: $DEFAULT_USERS)
    -b, --batch NUMBER      Batch size (default: $DEFAULT_BATCH_SIZE)
    -c, --concurrency NUMBER Concurrent operations (default: $DEFAULT_CONCURRENCY)
    -d, --database NAME     Database name (default: $DEFAULT_DB_NAME)
    -m, --mongo URI         MongoDB URI (default: $DEFAULT_MONGO_URI)
    -p, --password PASS     Default password (default: TestPass123!)
    -h, --help              Show this help message

PRESETS:
    --small                 Insert 1,000 users (quick test)
    --medium                Insert 10,000 users (medium test)
    --large                 Insert 100,000 users (full test)
    --xl                    Insert 500,000 users (stress test)
    --fast                  Use optimized settings for speed

EXAMPLES:
    $0                      # Insert 100k users using Node.js
    $0 --small              # Insert 1k users for testing
    $0 --large --fast       # Insert 100k users with optimized settings
    $0 go --users 50000     # Insert 50k users using Go script
    $0 --database testdb    # Insert into 'testdb' database

ENVIRONMENT VARIABLES:
    MONGO_URI              MongoDB connection string
    DB_NAME               Database name
    TOTAL_USERS           Number of users to insert
    BATCH_SIZE            Batch size for insertions
    CONCURRENCY           Concurrent operations

EOF
}

# Function to check prerequisites
check_prerequisites() {
    local script_type=$1
    
    print_info "Checking prerequisites for $script_type script..."
    
    case $script_type in
        "node")
            if ! command -v node &> /dev/null; then
                print_error "Node.js is not installed. Please install Node.js 16+ first."
                exit 1
            fi
            
            if ! command -v npm &> /dev/null; then
                print_error "npm is not installed. Please install npm first."
                exit 1
            fi
            
            if [ ! -f "package.json" ]; then
                print_error "package.json not found. Please run this script from the scripts directory."
                exit 1
            fi
            
            # Install dependencies if node_modules doesn't exist
            if [ ! -d "node_modules" ]; then
                print_info "Installing Node.js dependencies..."
                npm install
            fi
            ;;
            
        "go")
            if ! command -v go &> /dev/null; then
                print_error "Go is not installed. Please install Go 1.19+ first."
                exit 1
            fi
            
            if [ ! -f "insert-users.go" ]; then
                print_error "insert-users.go not found. Please run this script from the scripts directory."
                exit 1
            fi
            ;;
            
        "python")
            if ! command -v python3 &> /dev/null; then
                print_error "Python 3 is not installed. Please install Python 3.8+ first."
                exit 1
            fi
            
            # Check if pymongo is available
            if ! python3 -c "import pymongo" &> /dev/null; then
                print_error "pymongo is not installed. Install with: pip3 install pymongo bcrypt"
                exit 1
            fi
            ;;
    esac
    
    print_success "Prerequisites check passed"
}

# Function to check MongoDB connectivity
check_mongodb() {
    local mongo_uri=$1
    
    print_info "Checking MongoDB connectivity..."
    
    # Try to connect using mongosh if available, otherwise use mongo
    if command -v mongosh &> /dev/null; then
        if mongosh "$mongo_uri" --eval "db.adminCommand('ping')" &> /dev/null; then
            print_success "MongoDB is accessible"
        else
            print_error "Cannot connect to MongoDB at $mongo_uri"
            exit 1
        fi
    elif command -v mongo &> /dev/null; then
        if mongo "$mongo_uri" --eval "db.adminCommand('ping')" &> /dev/null; then
            print_success "MongoDB is accessible"
        else
            print_error "Cannot connect to MongoDB at $mongo_uri"
            exit 1
        fi
    else
        print_warning "MongoDB client not found. Skipping connectivity check."
    fi
}

# Function to estimate completion time
estimate_time() {
    local users=$1
    local batch_size=$2
    local concurrency=$3
    
    # Rough estimates based on typical performance
    local estimated_rate=1000  # users per second
    local estimated_time=$((users / estimated_rate))
    
    print_info "Estimated completion time: ${estimated_time} seconds ($(($estimated_time / 60)) minutes)"
}

# Function to run Node.js script
run_node_script() {
    local users=$1
    local batch_size=$2
    local concurrency=$3
    local database=$4
    local mongo_uri=$5
    local password=$6
    
    print_header "Running Node.js Script"
    
    # Set environment variables
    export TOTAL_USERS=$users
    export BATCH_SIZE=$batch_size
    export CONCURRENCY=$concurrency
    export DB_NAME=$database
    export MONGO_URI=$mongo_uri
    export DEFAULT_PASSWORD=$password
    
    # Run the script
    node insert-users.js
}

# Function to run Go script
run_go_script() {
    local users=$1
    local batch_size=$2
    local concurrency=$3
    local database=$4
    local mongo_uri=$5
    local password=$6
    
    print_header "Running Go Script"
    
    # Check if go.mod exists in parent directory
    if [ ! -f "../go.mod" ]; then
        print_error "go.mod not found in parent directory. Please run from the correct location."
        exit 1
    fi
    
    # Set environment variables for Go script
    export MONGO_URI=$mongo_uri
    export DB_NAME=$database
    export TOTAL_USERS=$users
    export BATCH_SIZE=$batch_size
    export CONCURRENCY=$concurrency
    export DEFAULT_PASSWORD=$password
    
    # Run the Go script
    cd .. && go run scripts/insert-users.go
}

# Function to show system resources
show_system_info() {
    print_header "System Information"
    echo "CPU Cores: $(nproc)"
    echo "Memory: $(free -h | grep Mem | awk '{print $2}')"
    echo "Available Memory: $(free -h | grep Mem | awk '{print $7}')"
    echo "Disk Space: $(df -h . | tail -1 | awk '{print $4}') available"
}

# Main function
main() {
    print_header "Bulk User Insertion Script"
    
    # Default values
    local users=$DEFAULT_USERS
    local batch_size=$DEFAULT_BATCH_SIZE
    local concurrency=$DEFAULT_CONCURRENCY
    local database=$DEFAULT_DB_NAME
    local mongo_uri=$DEFAULT_MONGO_URI
    local password="TestPass123!"
    local script_type="node"
    local fast_mode=false
    
    # Parse command line arguments
    while [[ $# -gt 0 ]]; do
        case $1 in
            -h|--help)
                show_help
                exit 0
                ;;
            -u|--users)
                users="$2"
                shift 2
                ;;
            -b|--batch)
                batch_size="$2"
                shift 2
                ;;
            -c|--concurrency)
                concurrency="$2"
                shift 2
                ;;
            -d|--database)
                database="$2"
                shift 2
                ;;
            -m|--mongo)
                mongo_uri="$2"
                shift 2
                ;;
            -p|--password)
                password="$2"
                shift 2
                ;;
            --small)
                users=1000
                shift
                ;;
            --medium)
                users=10000
                shift
                ;;
            --large)
                users=100000
                shift
                ;;
            --xl)
                users=500000
                shift
                ;;
            --fast)
                fast_mode=true
                shift
                ;;
            node|go|python)
                script_type="$1"
                shift
                ;;
            *)
                print_error "Unknown option: $1"
                show_help
                exit 1
                ;;
        esac
    done
    
    # Apply fast mode optimizations
    if [ "$fast_mode" = true ]; then
        batch_size=2000
        concurrency=20
        print_info "Fast mode enabled: batch_size=$batch_size, concurrency=$concurrency"
    fi
    
    # Validate parameters
    if [[ ! $users =~ ^[0-9]+$ ]] || [ $users -le 0 ]; then
        print_error "Users must be a positive integer"
        exit 1
    fi
    
    if [[ ! $batch_size =~ ^[0-9]+$ ]] || [ $batch_size -le 0 ] || [ $batch_size -gt 10000 ]; then
        print_error "Batch size must be between 1 and 10000"
        exit 1
    fi
    
    if [[ ! $concurrency =~ ^[0-9]+$ ]] || [ $concurrency -le 0 ] || [ $concurrency -gt 50 ]; then
        print_error "Concurrency must be between 1 and 50"
        exit 1
    fi
    
    # Show configuration
    print_header "Configuration"
    echo "Script Type: $script_type"
    echo "Total Users: $(printf "%'d" $users)"
    echo "Batch Size: $batch_size"
    echo "Concurrency: $concurrency"
    echo "Database: $database"
    echo "MongoDB URI: $mongo_uri"
    echo "Password: $password"
    echo ""
    
    # Show system information
    show_system_info
    echo ""
    
    # Check prerequisites
    check_prerequisites $script_type
    
    # Check MongoDB connectivity
    check_mongodb $mongo_uri
    
    # Estimate completion time
    estimate_time $users $batch_size $concurrency
    
    # Ask for confirmation for large insertions
    if [ $users -gt 50000 ]; then
        print_warning "You are about to insert $(printf "%'d" $users) users. This may take significant time and resources."
        read -p "Do you want to continue? (y/N): " -n 1 -r
        echo
        if [[ ! $REPLY =~ ^[Yy]$ ]]; then
            print_info "Operation cancelled."
            exit 0
        fi
    fi
    
    # Record start time
    local start_time=$(date +%s)
    
    # Run the appropriate script
    case $script_type in
        "node")
            run_node_script $users $batch_size $concurrency $database $mongo_uri $password
            ;;
        "go")
            run_go_script $users $batch_size $concurrency $database $mongo_uri $password
            ;;
        "python")
            print_error "Python script not implemented yet. Use 'node' or 'go'."
            exit 1
            ;;
        *)
            print_error "Unknown script type: $script_type"
            exit 1
            ;;
    esac
    
    # Calculate and display total time
    local end_time=$(date +%s)
    local total_time=$((end_time - start_time))
    local rate=$((users / total_time))
    
    print_header "Execution Summary"
    print_success "Total execution time: ${total_time} seconds ($(($total_time / 60)) minutes)"
    print_success "Average insertion rate: ${rate} users/second"
    print_success "Script completed successfully!"
    
    # Show final recommendations
    echo ""
    print_info "Next steps:"
    echo "1. Verify data in MongoDB using: mongosh $mongo_uri"
    echo "2. Run load tests: cd ../tests/load && ./run-comprehensive-test.sh"
    echo "3. Monitor system performance during tests"
}

# Run main function with all arguments
main "$@"