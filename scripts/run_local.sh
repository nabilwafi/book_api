#!/bin/bash

# Script to run the application locally without Docker

# Check if Go is installed
if ! command -v go &> /dev/null; then
    echo "Error: Go is not installed. Please install Go first."
    exit 1
}

# Check if PostgreSQL is running
if ! command -v psql &> /dev/null; then
    echo "Warning: PostgreSQL client not found. Make sure PostgreSQL server is running."
}

# Check if Redis is running
if ! command -v redis-cli &> /dev/null; then
    echo "Warning: Redis client not found. Make sure Redis server is running."
}

# Check if .env file exists
if [ ! -f .env ]; then
    echo "Warning: .env file not found. Creating a sample .env file..."
    cat > .env << EOL
# Database Configuration
DB_HOST=localhost
DB_PORT=5432
DB_USER=postgres
DB_PASSWORD=postgres
DB_NAME=go_circuit_db

# Redis Configuration
REDIS_HOST=localhost
REDIS_PORT=6379
REDIS_PASSWORD=

# JWT Configuration
JWT_SECRET=your_jwt_secret_key_change_this_in_production
JWT_EXPIRATION_HOURS=24

# Server Configuration
SERVER_PORT=8080

# Third-party API Configuration
THIRD_PARTY_API_URL=https://api.quotable.io

# Cache Configuration
CACHE_EXPIRATION_MINUTES=10

# Rate Limiter Configuration
RATE_LIMIT_REQUESTS=60
RATE_LIMIT_DURATION_MINUTES=1
EOL
    echo ".env file created. Please update it with your configuration."
}

# Download dependencies
echo "Downloading dependencies..."
go mod download

# Run the application
echo "Starting the application..."
go run cmd/main.go