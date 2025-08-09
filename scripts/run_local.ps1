# PowerShell script to run the application locally without Docker

# Check if Go is installed
if (-not (Get-Command go -ErrorAction SilentlyContinue)) {
    Write-Error "Error: Go is not installed. Please install Go first."
    exit 1
}

# Check if .env file exists
if (-not (Test-Path .env)) {
    Write-Warning ".env file not found. Creating a sample .env file..."
    @"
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
"@ | Out-File -FilePath .env -Encoding utf8
    Write-Output ".env file created. Please update it with your configuration."
}

# Download dependencies
Write-Output "Downloading dependencies..."
go mod download

# Run the application
Write-Output "Starting the application..."
go run cmd/main.go