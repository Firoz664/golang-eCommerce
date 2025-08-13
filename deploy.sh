#!/bin/bash

set -e

GREEN='\033[0;32m'
YELLOW='\033[1;33m'
RED='\033[0;31m'
NC='\033[0m'

COMPOSE_FILE="docker-compose.yml"
PROJECT_NAME="golang-ecomm"

log_info() {
    echo -e "${GREEN}[INFO]${NC} $1"
}

log_warning() {
    echo -e "${YELLOW}[WARNING]${NC} $1"
}

log_error() {
    echo -e "${RED}[ERROR]${NC} $1"
}

check_dependencies() {
    log_info "Checking dependencies..."
    
    if ! command -v docker &> /dev/null; then
        log_error "Docker is not installed. Please install Docker first."
        exit 1
    fi
    
    if ! command -v docker-compose &> /dev/null && ! docker compose version &> /dev/null; then
        log_error "Docker Compose is not installed. Please install Docker Compose first."
        exit 1
    fi
    
    log_info "Dependencies check passed!"
}

check_port_conflicts() {
    log_info "Checking for port conflicts..."
    
    ports=("8080:app" "27017:mongo" "6379:redis" "16686:jaeger" "14268:jaeger-collector" "9090:prometheus" "3000:grafana")
    conflicts=()
    
    for port_service in "${ports[@]}"; do
        port=$(echo "$port_service" | cut -d: -f1)
        service=$(echo "$port_service" | cut -d: -f2)
        
        if netstat -tulpn 2>/dev/null | grep -q ":$port " || ss -tulpn 2>/dev/null | grep -q ":$port "; then
            conflicts+=("$port ($service)")
        fi
    done
    
    if [ ${#conflicts[@]} -gt 0 ]; then
        log_error "Port conflicts detected:"
        for conflict in "${conflicts[@]}"; do
            log_error "  - Port $conflict is already in use"
        done
        log_warning "You can:"
        log_warning "  1. Stop the conflicting services"
        log_warning "  2. Use './deploy.sh clean' to stop any existing Docker containers"
        log_warning "  3. Modify docker-compose.yml to use different ports"
        
        read -p "Do you want to stop existing Docker containers and continue? (y/N): " -n 1 -r
        echo
        if [[ $REPLY =~ ^[Yy]$ ]]; then
            log_info "Stopping existing containers..."
            stop_services 2>/dev/null || true
            docker stop $(docker ps -q) 2>/dev/null || true
        else
            log_error "Deployment cancelled due to port conflicts."
            exit 1
        fi
    else
        log_info "No port conflicts detected!"
    fi
}

check_env_file() {
    if [ ! -f ".env" ]; then
        if [ -f ".env.example" ]; then
            log_warning ".env file not found. Copying from .env.example"
            cp .env.example .env
            log_warning "Please review and update .env file with your configuration"
        else
            log_warning ".env file not found and no .env.example available"
            log_warning "Using environment variables from docker-compose.yml"
        fi
    fi
}

build_services() {
    log_info "Building Docker images..."
    if docker compose version &> /dev/null; then
        docker compose -f $COMPOSE_FILE build --no-cache
    else
        docker-compose -f $COMPOSE_FILE build --no-cache
    fi
    log_info "Docker images built successfully!"
}

start_services() {
    log_info "Starting services..."
    if docker compose version &> /dev/null; then
        docker compose -f $COMPOSE_FILE up -d
    else
        docker-compose -f $COMPOSE_FILE up -d
    fi
    log_info "Services started successfully!"
}

stop_services() {
    log_info "Stopping services..."
    if docker compose version &> /dev/null; then
        docker compose -f $COMPOSE_FILE down
    else
        docker-compose -f $COMPOSE_FILE down
    fi
    log_info "Services stopped successfully!"
}

restart_services() {
    log_info "Restarting services..."
    stop_services
    start_services
    log_info "Services restarted successfully!"
}

show_status() {
    log_info "Service status:"
    if docker compose version &> /dev/null; then
        docker compose -f $COMPOSE_FILE ps
    else
        docker-compose -f $COMPOSE_FILE ps
    fi
}

show_logs() {
    local service=${1:-}
    if [ -n "$service" ]; then
        log_info "Showing logs for service: $service"
        if docker compose version &> /dev/null; then
            docker compose -f $COMPOSE_FILE logs -f $service
        else
            docker-compose -f $COMPOSE_FILE logs -f $service
        fi
    else
        log_info "Showing logs for all services:"
        if docker compose version &> /dev/null; then
            docker compose -f $COMPOSE_FILE logs -f
        else
            docker-compose -f $COMPOSE_FILE logs -f
        fi
    fi
}

clean_up() {
    log_info "Cleaning up Docker resources..."
    if docker compose version &> /dev/null; then
        docker compose -f $COMPOSE_FILE down -v --remove-orphans
    else
        docker-compose -f $COMPOSE_FILE down -v --remove-orphans
    fi
    
    log_info "Removing unused Docker images and volumes..."
    docker system prune -f
    docker volume prune -f
    
    log_info "Cleanup completed!"
}

health_check() {
    log_info "Performing health checks..."
    
    services=("app" "mongo" "redis" "jaeger" "prometheus" "grafana")
    
    for service in "${services[@]}"; do
        log_info "Checking health of $service..."
        if docker compose version &> /dev/null; then
            health=$(docker compose -f $COMPOSE_FILE ps --format json $service | jq -r '.[0].Health // "unknown"')
        else
            health=$(docker-compose -f $COMPOSE_FILE ps --format json $service | jq -r '.[0].Health // "unknown"' 2>/dev/null || echo "unknown")
        fi
        
        case $health in
            "healthy")
                log_info "$service is healthy ✓"
                ;;
            "unhealthy")
                log_error "$service is unhealthy ✗"
                ;;
            "starting")
                log_warning "$service is starting..."
                ;;
            *)
                log_warning "$service health status unknown"
                ;;
        esac
    done
    
    log_info "Health check completed!"
}

deploy() {
    log_info "Starting deployment process..."
    check_dependencies
    check_port_conflicts
    check_env_file
    build_services
    start_services
    
    log_info "Waiting for services to be ready..."
    sleep 10
    
    health_check
    show_status
    
    log_info "Deployment completed!"
    log_info "Application should be available at:"
    log_info "  - API: http://localhost:8080"
    log_info "  - Grafana: http://localhost:3000 (admin/admin)"
    log_info "  - Prometheus: http://localhost:9090"
    log_info "  - Jaeger: http://localhost:16686"
}

show_usage() {
    echo "Usage: $0 {deploy|start|stop|restart|status|logs|health|clean|help} [service]"
    echo ""
    echo "Commands:"
    echo "  deploy    - Full deployment (build, start, health check)"
    echo "  start     - Start all services"
    echo "  stop      - Stop all services"
    echo "  restart   - Restart all services"
    echo "  status    - Show service status"
    echo "  logs      - Show logs (optionally for specific service)"
    echo "  health    - Perform health checks"
    echo "  clean     - Clean up Docker resources"
    echo "  help      - Show this help message"
    echo ""
    echo "Examples:"
    echo "  $0 deploy"
    echo "  $0 logs app"
    echo "  $0 health"
}

case "${1:-help}" in
    deploy)
        deploy
        ;;
    start)
        check_dependencies
        start_services
        ;;
    stop)
        stop_services
        ;;
    restart)
        check_dependencies
        restart_services
        ;;
    status)
        show_status
        ;;
    logs)
        show_logs $2
        ;;
    health)
        health_check
        ;;
    clean)
        clean_up
        ;;
    help|--help|-h)
        show_usage
        ;;
    *)
        log_error "Unknown command: $1"
        show_usage
        exit 1
        ;;
esac