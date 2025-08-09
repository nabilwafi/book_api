# PowerShell Test Runner Script for Go Circuit Breaker Application
# This script provides comprehensive testing capabilities for Windows environment

param(
    [string]$TestType = "all",
    [switch]$Verbose,
    [switch]$Coverage,
    [switch]$Race,
    [switch]$Bench,
    [switch]$Clean,
    [switch]$Help,
    [int]$Timeout = 30
)

# Colors for output
$Red = "Red"
$Green = "Green"
$Yellow = "Yellow"
$Blue = "Cyan"
$White = "White"

# Function to display help
function Show-Help {
    Write-Host "Go Circuit Breaker Test Runner" -ForegroundColor $Blue
    Write-Host "================================" -ForegroundColor $Blue
    Write-Host ""
    Write-Host "Usage: .\scripts\run_tests.ps1 [OPTIONS]" -ForegroundColor $White
    Write-Host ""
    Write-Host "Test Types:" -ForegroundColor $Yellow
    Write-Host "  -TestType unit          Run unit tests only" -ForegroundColor $White
    Write-Host "  -TestType integration   Run integration tests only" -ForegroundColor $White
    Write-Host "  -TestType e2e           Run end-to-end tests only" -ForegroundColor $White
    Write-Host "  -TestType repo          Run repository tests only" -ForegroundColor $White
    Write-Host "  -TestType service       Run service tests only" -ForegroundColor $White
    Write-Host "  -TestType handler       Run handler tests only" -ForegroundColor $White
    Write-Host "  -TestType all           Run all tests (default)" -ForegroundColor $White
    Write-Host ""
    Write-Host "Options:" -ForegroundColor $Yellow
    Write-Host "  -Verbose               Enable verbose output" -ForegroundColor $White
    Write-Host "  -Coverage              Generate coverage report" -ForegroundColor $White
    Write-Host "  -Race                  Enable race detection" -ForegroundColor $White
    Write-Host "  -Bench                 Run benchmark tests" -ForegroundColor $White
    Write-Host "  -Clean                 Clean test artifacts before running" -ForegroundColor $White
    Write-Host "  -Timeout <seconds>     Set test timeout (default: 30)" -ForegroundColor $White
    Write-Host "  -Help                  Show this help message" -ForegroundColor $White
    Write-Host ""
    Write-Host "Examples:" -ForegroundColor $Yellow
    Write-Host "  .\scripts\run_tests.ps1 -TestType unit -Verbose" -ForegroundColor $White
    Write-Host "  .\scripts\run_tests.ps1 -Coverage -Race" -ForegroundColor $White
    Write-Host "  .\scripts\run_tests.ps1 -TestType e2e -Timeout 60" -ForegroundColor $White
    Write-Host "  .\scripts\run_tests.ps1 -Bench" -ForegroundColor $White
}

# Function to log messages with colors
function Write-Log {
    param(
        [string]$Message,
        [string]$Color = $White
    )
    Write-Host $Message -ForegroundColor $Color
}

# Function to run a command and check its exit code
function Invoke-TestCommand {
    param(
        [string]$Command,
        [string]$Description
    )
    
    Write-Log "Running: $Description" $Blue
    Write-Log "Command: $Command" $White
    
    $startTime = Get-Date
    Invoke-Expression $Command
    $exitCode = $LASTEXITCODE
    $endTime = Get-Date
    $duration = $endTime - $startTime
    
    if ($exitCode -eq 0) {
        Write-Log "✓ $Description completed successfully (Duration: $($duration.TotalSeconds.ToString('F2'))s)" $Green
        return $true
    } else {
        Write-Log "✗ $Description failed with exit code $exitCode" $Red
        return $false
    }
}

# Function to clean test artifacts
function Clear-TestArtifacts {
    Write-Log "Cleaning test artifacts..." $Blue
    
    # Clean Go test cache
    go clean -testcache
    
    # Remove coverage files
    if (Test-Path "coverage.out") { Remove-Item "coverage.out" -Force }
    if (Test-Path "coverage.html") { Remove-Item "coverage.html" -Force }
    
    # Remove profile files
    Get-ChildItem -Path "." -Filter "*.prof" | Remove-Item -Force
    
    # Remove test binaries
    Get-ChildItem -Path "." -Filter "*.test" | Remove-Item -Force
    Get-ChildItem -Path "." -Filter "*.exe" -Recurse | Where-Object { $_.Name -like "*test*" } | Remove-Item -Force
    
    Write-Log "✓ Test artifacts cleaned" $Green
}

# Function to setup test environment
function Set-TestEnvironment {
    Write-Log "Setting up test environment..." $Blue
    
    $env:GIN_MODE = "test"
    $env:JWT_SECRET = "test-jwt-secret-key"
    $env:DATABASE_URL = "memory://test.db"
    $env:REDIS_URL = "redis://localhost:6379/1"
    $env:TEST_VERBOSE = if ($Verbose) { "true" } else { "false" }
    
    Write-Log "✓ Test environment configured" $Green
}

# Function to check dependencies
function Test-Dependencies {
    Write-Log "Checking dependencies..." $Blue
    
    # Check if Go is installed
    try {
        $goVersion = go version
        Write-Log "✓ Go is installed: $goVersion" $Green
    } catch {
        Write-Log "✗ Go is not installed or not in PATH" $Red
        return $false
    }
    
    # Check if required Go modules are available
    $requiredModules = @(
        "github.com/stretchr/testify",
        "github.com/gin-gonic/gin"
    )
    
    foreach ($module in $requiredModules) {
        try {
            go list -m $module | Out-Null
            Write-Log "✓ Module available: $module" $Green
        } catch {
            Write-Log "⚠ Module not found: $module (will be downloaded during test)" $Yellow
        }
    }
    
    return $true
}

# Function to build test flags
function Get-TestFlags {
    $flags = @()
    
    if ($Verbose) {
        $flags += "-v"
    }
    
    if ($Race) {
        $flags += "-race"
    }
    
    if ($Coverage) {
        $flags += "-cover"
        $flags += "-coverprofile=coverage.out"
        $flags += "-covermode=atomic"
    }
    
    $flags += "-timeout"
    $flags += "${Timeout}s"
    
    return $flags -join " "
}

# Function to run specific test types
function Invoke-TestType {
    param([string]$Type)
    
    $flags = Get-TestFlags
    $success = $true
    
    switch ($Type.ToLower()) {
        "unit" {
            Write-Log "Running Unit Tests" $Yellow
            $success = Invoke-TestCommand "go test $flags ./internal/repository/... ./internal/service/... ./internal/testutils/..." "Unit Tests"
        }
        "integration" {
            Write-Log "Running Integration Tests" $Yellow
            $success = Invoke-TestCommand "go test $flags ./tests/integration/..." "Integration Tests"
        }
        "e2e" {
            Write-Log "Running End-to-End Tests" $Yellow
            $e2eFlags = $flags -replace "-race", ""  # Remove race flag for e2e tests as they might be slower
            $success = Invoke-TestCommand "go test $e2eFlags -timeout 60s ./tests/e2e/..." "End-to-End Tests"
        }
        "repo" {
            Write-Log "Running Repository Tests" $Yellow
            $success = Invoke-TestCommand "go test $flags ./internal/repository/..." "Repository Tests"
        }
        "service" {
            Write-Log "Running Service Tests" $Yellow
            $success = Invoke-TestCommand "go test $flags ./internal/service/..." "Service Tests"
        }
        "handler" {
            Write-Log "Running Handler Tests" $Yellow
            $success = Invoke-TestCommand "go test $flags ./internal/handler/..." "Handler Tests"
        }
        "all" {
            Write-Log "Running All Tests" $Yellow
            
            # Run linting first
            Write-Log "Checking code formatting..." $Blue
            $fmtResult = go fmt ./...
            if ($fmtResult) {
                Write-Log "⚠ Code formatting issues found. Run 'go fmt ./...' to fix" $Yellow
            } else {
                Write-Log "✓ Code formatting is correct" $Green
            }
            
            # Run go vet
            $success = Invoke-TestCommand "go vet ./..." "Go Vet"
            if (-not $success) { return $false }
            
            # Run unit tests
            $success = Invoke-TestCommand "go test $flags ./internal/repository/... ./internal/service/... ./internal/testutils/..." "Unit Tests"
            if (-not $success) { return $false }
            
            # Run integration tests
            $success = Invoke-TestCommand "go test $flags ./tests/integration/..." "Integration Tests"
            if (-not $success) { return $false }
            
            # Run e2e tests
            $e2eFlags = $flags -replace "-race", ""
            $success = Invoke-TestCommand "go test $e2eFlags -timeout 60s ./tests/e2e/..." "End-to-End Tests"
        }
        default {
            Write-Log "Unknown test type: $Type" $Red
            return $false
        }
    }
    
    return $success
}

# Function to run benchmark tests
function Invoke-BenchmarkTests {
    Write-Log "Running Benchmark Tests" $Yellow
    
    $benchFlags = "-bench=. -benchmem -timeout 60s"
    $success = $true
    
    # Run benchmarks for different packages
    $packages = @(
        "./tests/e2e/...",
        "./internal/service/...",
        "./internal/repository/..."
    )
    
    foreach ($package in $packages) {
        $result = Invoke-TestCommand "go test $benchFlags $package" "Benchmark Tests for $package"
        if (-not $result) {
            $success = $false
        }
    }
    
    return $success
}

# Function to generate coverage report
function New-CoverageReport {
    if (-not (Test-Path "coverage.out")) {
        Write-Log "No coverage file found. Run tests with -Coverage flag first." $Yellow
        return
    }
    
    Write-Log "Generating HTML coverage report..." $Blue
    
    try {
        go tool cover -html=coverage.out -o coverage.html
        Write-Log "✓ HTML coverage report generated: coverage.html" $Green
        
        # Try to open the coverage report
        if (Test-Path "coverage.html") {
            Write-Log "Opening coverage report in browser..." $Blue
            Start-Process "coverage.html"
        }
    } catch {
        Write-Log "✗ Failed to generate coverage report: $($_.Exception.Message)" $Red
    }
}

# Function to display test summary
function Show-TestSummary {
    param(
        [bool]$Success,
        [datetime]$StartTime
    )
    
    $endTime = Get-Date
    $totalDuration = $endTime - $StartTime
    
    Write-Host ""
    Write-Host "Test Summary" -ForegroundColor $Blue
    Write-Host "============" -ForegroundColor $Blue
    
    if ($Success) {
        Write-Log "✓ All tests completed successfully!" $Green
    } else {
        Write-Log "✗ Some tests failed!" $Red
    }
    
    Write-Log "Total Duration: $($totalDuration.TotalSeconds.ToString('F2')) seconds" $White
    Write-Log "Test Type: $TestType" $White
    
    if ($Coverage -and (Test-Path "coverage.out")) {
        Write-Log "Coverage report: coverage.out" $White
        
        # Show coverage summary
        try {
            $coverageOutput = go tool cover -func=coverage.out | Select-Object -Last 1
            Write-Log "Coverage: $coverageOutput" $White
        } catch {
            Write-Log "Could not parse coverage summary" $Yellow
        }
    }
    
    Write-Host ""
}

# Main execution
function Main {
    $startTime = Get-Date
    
    # Show help if requested
    if ($Help) {
        Show-Help
        return
    }
    
    Write-Log "Go Circuit Breaker Test Runner" $Blue
    Write-Log "==============================" $Blue
    Write-Host ""
    
    # Check dependencies
    if (-not (Test-Dependencies)) {
        Write-Log "Dependency check failed. Please install required dependencies." $Red
        exit 1
    }
    
    # Clean artifacts if requested
    if ($Clean) {
        Clear-TestArtifacts
    }
    
    # Setup test environment
    Set-TestEnvironment
    
    # Run tests
    $success = $true
    
    if ($Bench) {
        $success = Invoke-BenchmarkTests
    } else {
        $success = Invoke-TestType $TestType
    }
    
    # Generate coverage report if requested
    if ($Coverage -and $success) {
        New-CoverageReport
    }
    
    # Show summary
    Show-TestSummary $success $startTime
    
    # Exit with appropriate code
    if ($success) {
        exit 0
    } else {
        exit 1
    }
}

# Run main function
Main