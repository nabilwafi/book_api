# Environment Setup Script for Go Circuit Breaker Application
# Usage: .\scripts\env-setup.ps1 -Environment <dev|prod|test>

param(
    [Parameter(Mandatory=$true)]
    [ValidateSet("dev", "prod", "test", "development", "production", "testing")]
    [string]$Environment
)

# Function to copy environment file
function Copy-EnvironmentFile {
    param(
        [string]$SourceEnv,
        [string]$TargetFile = ".env"
    )
    
    $sourceFile = ".env.$SourceEnv"
    
    if (Test-Path $sourceFile) {
        Copy-Item $sourceFile $TargetFile -Force
        Write-Host "Environment file copied: $sourceFile -> $TargetFile" -ForegroundColor Green
        
        # Display current environment settings
        Write-Host "`nCurrent Environment Settings:" -ForegroundColor Cyan
        Write-Host "================================" -ForegroundColor Cyan
        Get-Content $TargetFile | Where-Object { $_ -match '^[^#].*=' } | ForEach-Object {
            $parts = $_ -split '=', 2
            if ($parts.Count -eq 2) {
                $key = $parts[0].Trim()
                $value = $parts[1].Trim()
                # Mask sensitive values
                if ($key -match '(PASSWORD|SECRET|KEY)') {
                    $value = "***MASKED***"
                }
                Write-Host "$key = $value" -ForegroundColor White
            }
        }
        Write-Host "================================`n" -ForegroundColor Cyan
    } else {
        Write-Error "Environment file not found: $sourceFile"
        exit 1
    }
}

# Function to validate environment
function Test-EnvironmentRequirements {
    param([string]$Env)
    
    Write-Host "Validating environment requirements for: $Env" -ForegroundColor Yellow
    
    # Check if required tools are installed
    $requiredTools = @()
    
    switch ($Env) {
        { $_ -in @("development", "dev") } {
            $requiredTools = @("go", "docker", "docker-compose")
        }
        { $_ -in @("production", "prod") } {
            $requiredTools = @("go")
        }
        { $_ -in @("testing", "test") } {
            $requiredTools = @("go")
        }
    }
    
    foreach ($tool in $requiredTools) {
        try {
            $null = Get-Command $tool -ErrorAction Stop
            Write-Host "$tool is installed" -ForegroundColor Green
        } catch {
            Write-Warning "$tool is not installed or not in PATH"
        }
    }
}

# Function to setup database for testing
function Initialize-TestDatabase {
    Write-Host "Setting up test database..." -ForegroundColor Yellow
    
    # Check if test database container is running
    $testDbContainer = docker ps --filter "name=test-postgres" --format "table {{.Names}}" | Select-String "test-postgres"
    
    if (-not $testDbContainer) {
        Write-Host "Starting test database container..." -ForegroundColor Blue
        docker run -d `
            --name test-postgres `
            -e POSTGRES_USER=test_user `
            -e POSTGRES_PASSWORD=test_password `
            -e POSTGRES_DB=go_circuit_test_db `
            -p 5433:5432 `
            postgres:15-alpine
        
        # Wait for database to be ready
        Write-Host "Waiting for test database to be ready..." -ForegroundColor Yellow
        Start-Sleep -Seconds 10
    }
    
    Write-Host "Test database is ready" -ForegroundColor Green
}

# Function to setup Redis for testing
function Initialize-TestRedis {
    Write-Host "Setting up test Redis..." -ForegroundColor Yellow
    
    # Check if test Redis container is running
    $testRedisContainer = docker ps --filter "name=test-redis" --format "table {{.Names}}" | Select-String "test-redis"
    
    if (-not $testRedisContainer) {
        Write-Host "Starting test Redis container..." -ForegroundColor Blue
        docker run -d `
            --name test-redis `
            -p 6380:6379 `
            redis:7-alpine
        
        Start-Sleep -Seconds 5
    }
    
    Write-Host "Test Redis is ready" -ForegroundColor Green
}

# Main execution
Write-Host "Go Circuit Breaker - Environment Setup" -ForegroundColor Magenta
Write-Host "=========================================`n" -ForegroundColor Magenta

# Normalize environment name
$normalizedEnv = switch ($Environment.ToLower()) {
    { $_ -in @("dev", "development") } { "development" }
    { $_ -in @("prod", "production") } { "production" }
    { $_ -in @("test", "testing") } { "testing" }
    default { $Environment }
}

Write-Host "Setting up environment: $normalizedEnv" -ForegroundColor Blue

# Validate requirements
Test-EnvironmentRequirements -Env $normalizedEnv

# Copy environment file
Copy-EnvironmentFile -SourceEnv $normalizedEnv

# Setup additional services for testing
if ($normalizedEnv -eq "testing") {
    Write-Host "`nSetting up testing environment..." -ForegroundColor Cyan
    
    # Check if Docker is available
    try {
        $null = Get-Command docker -ErrorAction Stop
        Initialize-TestDatabase
        Initialize-TestRedis
    } catch {
        Write-Warning "Docker not available. Please ensure test database and Redis are running manually."
    }
}

# Environment-specific instructions
Write-Host "`nNext Steps:" -ForegroundColor Cyan
switch ($normalizedEnv) {
    "development" {
        Write-Host "1. Run: docker-compose up -d (to start local services)" -ForegroundColor White
        Write-Host "2. Run: go run cmd/main.go (to start the application)" -ForegroundColor White
        Write-Host "3. Access: http://localhost:8080" -ForegroundColor White
    }
    "production" {
        Write-Host "1. Ensure all environment variables are set in your deployment system" -ForegroundColor White
        Write-Host "2. Run: go build -o app cmd/main.go" -ForegroundColor White
        Write-Host "3. Run: ./app" -ForegroundColor White
    }
    "testing" {
        Write-Host "1. Run: go test ./... (to run all tests)" -ForegroundColor White
        Write-Host "2. Run: go test -v ./... (for verbose output)" -ForegroundColor White
        Write-Host "3. Run: go test -cover ./... (for coverage report)" -ForegroundColor White
    }
}

Write-Host "`nEnvironment setup completed successfully!" -ForegroundColor Green