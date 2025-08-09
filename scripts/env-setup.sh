#!/bin/bash

# Environment Setup Script for Go Circuit Breaker Application
# Usage: ./scripts/env-setup.sh <dev|prod|test>

set -e

# Colors for output
RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
BLUE='\033[0;34m'
MAGENTA='\033[0;35m'
CYAN='\033[0;36m'
WHITE='\033[1;37m'
NC='\033[0m' # No Color

# Function to print colored output
print_color() {
    local color=$1
    local message=$2
    echo -e "${color}${message}${NC}"
}

# Function to copy environment file
copy_environment_file() {
    local source_env=$1
    local target_file=".env"
    local source_file=".env.$source_env"
    
    if [[ -f "$source_file" ]]; then
        cp "$source_file" "$target_file"
        print_color $GREEN "✅ Environment file copied: $source_file -> $target_file"
        
        # Display current environment settings
        print_color $CYAN "\n📋 Current Environment Settings:"
        print_color $CYAN "================================"
        
        while IFS='=' read -r key value; do
            if [[ $key =~ ^[^#].*$ ]] && [[ -n $value ]]; then
                # Mask sensitive values
                if [[ $key =~ (PASSWORD|SECRET|KEY) ]]; then
                    value="***MASKED***"
                fi
                print_color $WHITE "$key = $value"
            fi
        done < "$target_file"
        
        print_color $CYAN "================================\n"
    else
        print_color $RED "❌ Environment file not found: $source_file"
        exit 1
    fi
}

# Function to validate environment
validate_environment_requirements() {
    local env=$1
    
    print_color $YELLOW "🔍 Validating environment requirements for: $env"
    
    # Check if required tools are installed
    local required_tools=()
    
    case $env in
        "development")
            required_tools=("go" "docker" "docker-compose")
            ;;
        "production")
            required_tools=("go")
            ;;
        "testing")
            required_tools=("go")
            ;;
    esac
    
    for tool in "${required_tools[@]}"; do
        if command -v "$tool" &> /dev/null; then
            print_color $GREEN "✅ $tool is installed"
        else
            print_color $YELLOW "⚠️  $tool is not installed or not in PATH"
        fi
    done
}

# Function to setup database for testing
initialize_test_database() {
    print_color $YELLOW "🗄️  Setting up test database..."
    
    # Check if test database container is running
    if ! docker ps --filter "name=test-postgres" --format "table {{.Names}}" | grep -q "test-postgres"; then
        print_color $BLUE "🚀 Starting test database container..."
        docker run -d \
            --name test-postgres \
            -e POSTGRES_USER=test_user \
            -e POSTGRES_PASSWORD=test_password \
            -e POSTGRES_DB=go_circuit_test_db \
            -p 5433:5432 \
            postgres:15-alpine
        
        # Wait for database to be ready
        print_color $YELLOW "⏳ Waiting for test database to be ready..."
        sleep 10
    fi
    
    print_color $GREEN "✅ Test database is ready"
}

# Function to setup Redis for testing
initialize_test_redis() {
    print_color $YELLOW "🔴 Setting up test Redis..."
    
    # Check if test Redis container is running
    if ! docker ps --filter "name=test-redis" --format "table {{.Names}}" | grep -q "test-redis"; then
        print_color $BLUE "🚀 Starting test Redis container..."
        docker run -d \
            --name test-redis \
            -p 6380:6379 \
            redis:7-alpine
        
        sleep 5
    fi
    
    print_color $GREEN "✅ Test Redis is ready"
}

# Function to cleanup test containers
cleanup_test_containers() {
    print_color $YELLOW "🧹 Cleaning up test containers..."
    
    # Stop and remove test containers
    docker stop test-postgres test-redis 2>/dev/null || true
    docker rm test-postgres test-redis 2>/dev/null || true
    
    print_color $GREEN "✅ Test containers cleaned up"
}

# Function to show usage
show_usage() {
    echo "Usage: $0 <environment> [options]"
    echo ""
    echo "Environments:"
    echo "  dev, development    - Development environment"
    echo "  prod, production    - Production environment"
    echo "  test, testing       - Testing environment"
    echo ""
    echo "Options:"
    echo "  --cleanup          - Cleanup test containers (testing env only)"
    echo "  --help, -h         - Show this help message"
    echo ""
    echo "Examples:"
    echo "  $0 dev"
    echo "  $0 production"
    echo "  $0 test --cleanup"
}

# Parse command line arguments
ENVIRONMENT=""
CLEANUP=false

while [[ $# -gt 0 ]]; do
    case $1 in
        dev|development|prod|production|test|testing)
            ENVIRONMENT=$1
            shift
            ;;
        --cleanup)
            CLEANUP=true
            shift
            ;;
        --help|-h)
            show_usage
            exit 0
            ;;
        *)
            print_color $RED "❌ Unknown option: $1"
            show_usage
            exit 1
            ;;
    esac
done

# Check if environment is provided
if [[ -z "$ENVIRONMENT" ]]; then
    print_color $RED "❌ Environment is required"
    show_usage
    exit 1
fi

# Main execution
print_color $MAGENTA "🚀 Go Circuit Breaker - Environment Setup"
print_color $MAGENTA "=========================================\n"

# Normalize environment name
case $ENVIRONMENT in
    "dev"|"development")
        NORMALIZED_ENV="development"
        ;;
    "prod"|"production")
        NORMALIZED_ENV="production"
        ;;
    "test"|"testing")
        NORMALIZED_ENV="testing"
        ;;
    *)
        NORMALIZED_ENV=$ENVIRONMENT
        ;;
esac

print_color $BLUE "🎯 Setting up environment: $NORMALIZED_ENV"

# Handle cleanup option
if [[ $CLEANUP == true ]]; then
    if [[ $NORMALIZED_ENV == "testing" ]]; then
        cleanup_test_containers
        exit 0
    else
        print_color $YELLOW "⚠️  Cleanup option is only available for testing environment"
    fi
fi

# Validate requirements
validate_environment_requirements "$NORMALIZED_ENV"

# Copy environment file
copy_environment_file "$NORMALIZED_ENV"

# Setup additional services for testing
if [[ $NORMALIZED_ENV == "testing" ]]; then
    print_color $CYAN "\n🧪 Setting up testing environment..."
    
    # Check if Docker is available
    if command -v docker &> /dev/null; then
        initialize_test_database
        initialize_test_redis
    else
        print_color $YELLOW "⚠️  Docker not available. Please ensure test database and Redis are running manually."
    fi
fi

# Environment-specific instructions
print_color $CYAN "\n📝 Next Steps:"
case $NORMALIZED_ENV in
    "development")
        print_color $WHITE "1. Run: docker-compose up -d (to start local services)"
        print_color $WHITE "2. Run: go run cmd/main.go (to start the application)"
        print_color $WHITE "3. Access: http://localhost:8080"
        ;;
    "production")
        print_color $WHITE "1. Ensure all environment variables are set in your deployment system"
        print_color $WHITE "2. Run: go build -o app cmd/main.go"
        print_color $WHITE "3. Run: ./app"
        ;;
    "testing")
        print_color $WHITE "1. Run: go test ./... (to run all tests)"
        print_color $WHITE "2. Run: go test -v ./... (for verbose output)"
        print_color $WHITE "3. Run: go test -cover ./... (for coverage report)"
        print_color $WHITE "4. Run: $0 test --cleanup (to cleanup test containers)"
        ;;
esac

print_color $GREEN "\n✨ Environment setup completed successfully!"