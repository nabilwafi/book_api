package config

import (
	"fmt"
	"log"
	"os"
	"runtime"
	"strings"
)

// EnvironmentInfo holds information about the current environment
type EnvironmentInfo struct {
	Name        string
	Description string
	Features    []string
	Warnings    []string
}

// GetEnvironmentInfo returns detailed information about the current environment
func GetEnvironmentInfo(cfg *Config) *EnvironmentInfo {
	switch cfg.Environment {
	case EnvironmentProduction:
		return &EnvironmentInfo{
			Name:        "Production",
			Description: "Optimized for performance, security, and reliability",
			Features: []string{
				"Security hardening enabled",
				"Performance optimizations active",
				"Comprehensive monitoring",
				"Structured JSON logging",
				"Rate limiting enforced",
				"Circuit breaker protection",
			},
			Warnings: getProductionWarnings(cfg),
		}
	case EnvironmentTesting:
		return &EnvironmentInfo{
			Name:        "Testing",
			Description: "Configured for automated testing and CI/CD",
			Features: []string{
				"Mock services enabled",
				"Fast timeouts for quick feedback",
				"Test data cleanup",
				"Minimal logging",
				"Relaxed security for testing",
				"Parallel test execution",
			},
			Warnings: getTestingWarnings(cfg),
		}
	default: // Development
		return &EnvironmentInfo{
			Name:        "Development",
			Description: "Optimized for developer experience and debugging",
			Features: []string{
				"Debug mode enabled",
				"Verbose logging",
				"Hot reload support",
				"Relaxed rate limiting",
				"Development-friendly CORS",
				"Extended timeouts",
			},
			Warnings: getDevelopmentWarnings(cfg),
		}
	}
}

// getProductionWarnings returns warnings specific to production environment
func getProductionWarnings(cfg *Config) []string {
	var warnings []string
	
	if cfg.JWTPrivateKeyPath == "keys/jwt_private_key.pem" {
		warnings = append(warnings, "CRITICAL: Using default JWT private key path")
	}
	
	if !cfg.TLSEnabled {
		warnings = append(warnings, "TLS is not enabled")
	}
	
	if cfg.Debug {
		warnings = append(warnings, "Debug mode is enabled")
	}
	
	if cfg.LogLevel == "debug" {
		warnings = append(warnings, "Debug logging level in production")
	}
	
	if cfg.CORSAllowedOrigins == "*" {
		warnings = append(warnings, "CORS allows all origins")
	}
	
	return warnings
}

// getDevelopmentWarnings returns warnings specific to development environment
func getDevelopmentWarnings(cfg *Config) []string {
	var warnings []string
	
	if cfg.TLSEnabled {
		warnings = append(warnings, "TLS is enabled (unusual for development)")
	}
	
	return warnings
}

// getTestingWarnings returns warnings specific to testing environment
func getTestingWarnings(cfg *Config) []string {
	var warnings []string
	
	if !cfg.MockExternalAPIs {
		warnings = append(warnings, "External APIs are not mocked")
	}
	
	if !cfg.CleanupTestData {
		warnings = append(warnings, "Test data cleanup is disabled")
	}
	
	return warnings
}

// PrintEnvironmentInfo prints detailed environment information
func PrintEnvironmentInfo(cfg *Config) {
	info := GetEnvironmentInfo(cfg)
	
	fmt.Println("\n" + strings.Repeat("=", 60))
	fmt.Printf("🌍 ENVIRONMENT: %s\n", info.Name)
	fmt.Printf("📝 %s\n", info.Description)
	fmt.Println(strings.Repeat("=", 60))
	
	// Print features
	fmt.Println("\n✨ FEATURES:")
	for _, feature := range info.Features {
		fmt.Printf("  ✅ %s\n", feature)
	}
	
	// Print warnings if any
	if len(info.Warnings) > 0 {
		fmt.Println("\n⚠️  WARNINGS:")
		for _, warning := range info.Warnings {
			fmt.Printf("  ⚠️  %s\n", warning)
		}
	}
	
	// Print system information
	fmt.Println("\n🖥️  SYSTEM INFO:")
	fmt.Printf("  🐹 Go Version: %s\n", runtime.Version())
	fmt.Printf("  💻 OS/Arch: %s/%s\n", runtime.GOOS, runtime.GOARCH)
	fmt.Printf("  🧮 CPUs: %d\n", runtime.NumCPU())
	
	// Print configuration summary
	fmt.Println("\n⚙️  CONFIG SUMMARY:")
	fmt.Printf("  🌐 Server Port: %s\n", cfg.ServerPort)
	fmt.Printf("  🗄️  Database: %s:%s/%s\n", cfg.DBHost, cfg.DBPort, cfg.DBName)
	fmt.Printf("  🔴 Redis: %s:%s\n", cfg.RedisHost, cfg.RedisPort)
	fmt.Printf("  📊 Metrics: %v (Port: %s)\n", cfg.MetricsEnabled, cfg.MetricsPort)
	fmt.Printf("  🔍 Elasticsearch: %v\n", cfg.ElasticsearchEnabled)
	fmt.Printf("  📝 Log Level: %s\n", cfg.LogLevel)
	fmt.Printf("  🔒 TLS: %v\n", cfg.TLSEnabled)
	
	fmt.Println(strings.Repeat("=", 60) + "\n")
}

// ValidateEnvironment performs environment-specific validation
func ValidateEnvironment(cfg *Config) error {
	switch cfg.Environment {
	case EnvironmentProduction:
		return validateProduction(cfg)
	case EnvironmentTesting:
		return validateTesting(cfg)
	case EnvironmentDevelopment:
		return validateDevelopment(cfg)
	default:
		log.Printf("Unknown environment: %s, skipping validation", cfg.Environment)
		return nil
	}
}

// validateProduction validates production-specific requirements
func validateProduction(cfg *Config) error {
	if cfg.JWTPrivateKeyPath == "keys/jwt_private_key.pem" {
		return fmt.Errorf("production environment requires a secure JWT private key path")
	}
	
	if cfg.JWTPublicKeyPath == "keys/jwt_public_key.pem" {
		return fmt.Errorf("production environment requires a secure JWT public key path")
	}
	
	if cfg.Debug {
		log.Println("WARNING: Debug mode is enabled in production")
	}
	
	return nil
}

// validateDevelopment validates development-specific requirements
func validateDevelopment(cfg *Config) error {
	// Development environment is generally more permissive
	// Add any development-specific validations here
	return nil
}

// validateTesting validates testing-specific requirements
func validateTesting(cfg *Config) error {
	// Ensure testing environment has appropriate settings
	if !cfg.TestMode {
		log.Println("WARNING: Test mode is not enabled but using testing environment")
	}
	
	return nil
}

// SetEnvironmentDefaults sets environment-specific defaults
func SetEnvironmentDefaults(cfg *Config) {
	switch cfg.Environment {
	case EnvironmentProduction:
		setProductionDefaults(cfg)
	case EnvironmentTesting:
		setTestingDefaults(cfg)
	case EnvironmentDevelopment:
		setDevelopmentDefaults(cfg)
	}
}

// setProductionDefaults sets production-specific defaults
func setProductionDefaults(cfg *Config) {
	// Override certain settings for production safety
	if cfg.LogLevel == "debug" {
		cfg.LogLevel = "info"
		log.Println("INFO: Changed log level from debug to info for production")
	}
	
	if cfg.GinMode != "release" {
		cfg.GinMode = "release"
		os.Setenv("GIN_MODE", "release")
	}
}

// setDevelopmentDefaults sets development-specific defaults
func setDevelopmentDefaults(cfg *Config) {
	// Development-friendly defaults
	if cfg.GinMode != "debug" {
		cfg.GinMode = "debug"
		os.Setenv("GIN_MODE", "debug")
	}
}

// setTestingDefaults sets testing-specific defaults
func setTestingDefaults(cfg *Config) {
	// Testing-specific defaults
	if cfg.GinMode != "test" {
		cfg.GinMode = "test"
		os.Setenv("GIN_MODE", "test")
	}
	
	// Ensure test mode is enabled
	if !cfg.TestMode {
		cfg.TestMode = true
		log.Println("INFO: Enabled test mode for testing environment")
	}
}