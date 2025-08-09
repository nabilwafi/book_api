package config

import (
	"fmt"
	"os"
	"strconv"
	"time"

	"github.com/joho/godotenv"
)

// Environment constants
const (
	EnvironmentDevelopment = "development"
	EnvironmentProduction  = "production"
	EnvironmentTesting     = "testing"
)

// Config holds all configuration for the application
type Config struct {
	// Environment
	Environment string
	Debug       bool
	GinMode     string

	// Database configuration
	DBHost                    string
	DBPort                    string
	DBUser                    string
	DBPassword                string
	DBName                    string
	DBSSLMode                 string
	DBMaxOpenConns            int
	DBMaxIdleConns            int
	DBConnMaxLifetimeMinutes  int
	DBAutoMigrate             bool
	DBResetOnStart            bool

	// Redis configuration
	RedisHost     string
	RedisPort     string
	RedisPassword string
	RedisDB       int
	RedisSSL      bool

	// JWT configuration
	JWTPrivateKeyPath string
	JWTPublicKeyPath  string
	JWTExpirationHrs  int

	// Server configuration
	ServerPort           string
	ServerReadTimeout    int
	ServerWriteTimeout   int
	ServerIdleTimeout    int
	MaxHeaderBytes       int

	// Third Party API
	ThirdPartyAPIURL   string
	APITimeoutSeconds  int

	// Cache configuration
	CacheExpirationMins int

	// Rate limiting
	RateLimitRequests int
	RateLimitDuration time.Duration
	RateLimitEnabled  bool
	RateLimitBurst    int

	// Elasticsearch configuration
	ElasticsearchURL      string
	ElasticsearchIndex    string
	ElasticsearchUsername string
	ElasticsearchPassword string
	ElasticsearchEnabled  bool

	// Logging configuration
	LogLevel        string
	LogFormat       string
	LogOutput       string
	LogFilePath     string
	LogMaxSizeMB    int
	LogMaxBackups   int
	LogMaxAgeDays   int
	LogSilent       bool

	// Security settings
	TLSEnabled       bool
	TLSCertFile      string
	TLSKeyFile       string
	HSTSMaxAge       int
	CSRFProtection   bool
	AuthRequired     bool

	// CORS settings
	CORSAllowedOrigins string
	CORSAllowedMethods string
	CORSAllowedHeaders string
	CORSCredentials    bool

	// Metrics and monitoring
	MetricsEnabled      bool
	MetricsPort         string
	PrometheusEnabled   bool
	HealthCheckEnabled  bool
	HealthCheckPath     string

	// File upload settings
	MaxFileSizeMB int
	UploadPath    string

	// Circuit breaker settings
	CircuitBreakerTimeout     int
	CircuitBreakerMaxRequests int
	CircuitBreakerInterval    int
	CircuitBreakerRatio       float64

	// Graceful shutdown
	GracefulShutdownTimeout int

	// Testing specific
	TestMode                 bool
	CleanupTestData          bool
	TestDataRetentionHours   int
	MockExternalAPIs         bool
	IntegrationTestEnabled   bool
	CoverageEnabled          bool
	CoverageThreshold        int
	TestParallel             bool
	MaxTestWorkers           int
}

// LoadConfig loads configuration from environment variables
func LoadConfig() (*Config, error) {
	// Determine environment
	env := getEnv("ENVIRONMENT", EnvironmentDevelopment)
	
	// Load environment-specific .env file
	var envFile string
	switch env {
	case EnvironmentProduction:
		envFile = ".env.production"
	case EnvironmentTesting:
		envFile = ".env.testing"
	default:
		envFile = ".env"
	}
	
	// Load .env file if it exists
	err := godotenv.Load(envFile)
	if err != nil {
		fmt.Printf("Warning: %s file not found, using environment variables\n", envFile)
	}

	// Parse integer values with error handling
	jwtExpirationHrs := parseInt("JWT_EXPIRATION_HOURS", 24)
	cacheExpirationMins := parseInt("CACHE_EXPIRATION_MINUTES", 10)
	rateLimitRequests := parseInt("RATE_LIMIT_REQUESTS", 60)
	rateLimitDurationMins := parseInt("RATE_LIMIT_DURATION_MINUTES", 1)
	dbMaxOpenConns := parseInt("DB_MAX_OPEN_CONNS", 25)
	dbMaxIdleConns := parseInt("DB_MAX_IDLE_CONNS", 5)
	dbConnMaxLifetimeMinutes := parseInt("DB_CONN_MAX_LIFETIME_MINUTES", 5)
	redisDB := parseInt("REDIS_DB", 0)
	serverReadTimeout := parseInt("SERVER_READ_TIMEOUT", 30)
	serverWriteTimeout := parseInt("SERVER_WRITE_TIMEOUT", 30)
	serverIdleTimeout := parseInt("SERVER_IDLE_TIMEOUT", 120)
	apiTimeoutSeconds := parseInt("API_TIMEOUT_SECONDS", 10)
	rateLimitBurst := parseInt("RATE_LIMIT_BURST", 10)
	hstsMaxAge := parseInt("HSTS_MAX_AGE", 31536000)
	maxFileSizeMB := parseInt("MAX_FILE_SIZE_MB", 10)
	circuitBreakerTimeout := parseInt("CIRCUIT_BREAKER_TIMEOUT", 30)
	circuitBreakerMaxRequests := parseInt("CIRCUIT_BREAKER_MAX_REQUESTS", 3)
	circuitBreakerInterval := parseInt("CIRCUIT_BREAKER_INTERVAL", 60)
	gracefulShutdownTimeout := parseInt("GRACEFUL_SHUTDOWN_TIMEOUT", 30)
	testDataRetentionHours := parseInt("TEST_DATA_RETENTION_HOURS", 1)
	coverageThreshold := parseInt("COVERAGE_THRESHOLD", 80)
	maxTestWorkers := parseInt("MAX_TEST_WORKERS", 4)
	logMaxSizeMB := parseInt("LOG_MAX_SIZE_MB", 100)
	logMaxBackups := parseInt("LOG_MAX_BACKUPS", 10)
	logMaxAgeDays := parseInt("LOG_MAX_AGE_DAYS", 30)
	maxHeaderBytes := parseInt("MAX_HEADER_BYTES", 1048576)

	// Parse float values
	circuitBreakerRatio := parseFloat("CIRCUIT_BREAKER_RATIO", 0.6)

	// Parse boolean values
	debug := parseBool("DEBUG", false)
	dbAutoMigrate := parseBool("DB_AUTO_MIGRATE", false)
	dbResetOnStart := parseBool("DB_RESET_ON_START", false)
	redisSSL := parseBool("REDIS_SSL", false)
	rateLimitEnabled := parseBool("RATE_LIMIT_ENABLED", true)
	elasticsearchEnabled := parseBool("ELASTICSEARCH_ENABLED", true)
	logSilent := parseBool("LOG_SILENT", false)
	tlsEnabled := parseBool("TLS_ENABLED", false)
	csrfProtection := parseBool("CSRF_PROTECTION", false)
	authRequired := parseBool("AUTH_REQUIRED", true)
	corsCredentials := parseBool("CORS_CREDENTIALS", false)
	metricsEnabled := parseBool("METRICS_ENABLED", true)
	prometheusEnabled := parseBool("PROMETHEUS_ENABLED", true)
	healthCheckEnabled := parseBool("HEALTH_CHECK_ENABLED", true)
	testMode := parseBool("TEST_MODE", false)
	cleanupTestData := parseBool("CLEANUP_TEST_DATA", false)
	mockExternalAPIs := parseBool("MOCK_EXTERNAL_APIS", false)
	integrationTestEnabled := parseBool("INTEGRATION_TEST_ENABLED", false)
	coverageEnabled := parseBool("COVERAGE_ENABLED", false)
	testParallel := parseBool("TEST_PARALLEL", false)

	// Set GIN mode based on environment
	ginMode := "release"
	if env == EnvironmentDevelopment {
		ginMode = "debug"
	} else if env == EnvironmentTesting {
		ginMode = "test"
	}
	if envGinMode := getEnv("GIN_MODE", ""); envGinMode != "" {
		ginMode = envGinMode
	}

	return &Config{
		// Environment
		Environment: env,
		Debug:       debug,
		GinMode:     ginMode,

		// Database configuration
		DBHost:                   getEnv("DB_HOST", "localhost"),
		DBPort:                   getEnv("DB_PORT", "5432"),
		DBUser:                   getEnv("DB_USER", "postgres"),
		DBPassword:               getEnv("DB_PASSWORD", "postgres"),
		DBName:                   getEnv("DB_NAME", "go_circuit_db"),
		DBSSLMode:                getEnv("DB_SSL_MODE", "disable"),
		DBMaxOpenConns:           dbMaxOpenConns,
		DBMaxIdleConns:           dbMaxIdleConns,
		DBConnMaxLifetimeMinutes: dbConnMaxLifetimeMinutes,
		DBAutoMigrate:            dbAutoMigrate,
		DBResetOnStart:           dbResetOnStart,

		// Redis configuration
		RedisHost:     getEnv("REDIS_HOST", "localhost"),
		RedisPort:     getEnv("REDIS_PORT", "6379"),
		RedisPassword: getEnv("REDIS_PASSWORD", ""),
		RedisDB:       redisDB,
		RedisSSL:      redisSSL,

		// JWT configuration
		JWTPrivateKeyPath: getEnv("JWT_PRIVATE_KEY_PATH", "keys/jwt_private_key.pem"),
		JWTPublicKeyPath:  getEnv("JWT_PUBLIC_KEY_PATH", "keys/jwt_public_key.pem"),
		JWTExpirationHrs:  jwtExpirationHrs,

		// Server configuration
		ServerPort:         getEnv("SERVER_PORT", "8080"),
		ServerReadTimeout:  serverReadTimeout,
		ServerWriteTimeout: serverWriteTimeout,
		ServerIdleTimeout:  serverIdleTimeout,
		MaxHeaderBytes:     maxHeaderBytes,

		// Third Party API
		ThirdPartyAPIURL:  getEnv("THIRD_PARTY_API_URL", "https://api.quotable.io"),
		APITimeoutSeconds: apiTimeoutSeconds,

		// Cache configuration
		CacheExpirationMins: cacheExpirationMins,

		// Rate limiting
		RateLimitRequests: rateLimitRequests,
		RateLimitDuration: time.Duration(rateLimitDurationMins) * time.Minute,
		RateLimitEnabled:  rateLimitEnabled,
		RateLimitBurst:    rateLimitBurst,

		// Elasticsearch configuration
		ElasticsearchURL:      getEnv("ELASTICSEARCH_URL", "http://localhost:9200"),
		ElasticsearchIndex:    getEnv("ELASTICSEARCH_INDEX", "go_book_api_logs"),
		ElasticsearchUsername: getEnv("ELASTICSEARCH_USERNAME", ""),
		ElasticsearchPassword: getEnv("ELASTICSEARCH_PASSWORD", ""),
		ElasticsearchEnabled:  elasticsearchEnabled,

		// Logging configuration
		LogLevel:      getEnv("LOG_LEVEL", "info"),
		LogFormat:     getEnv("LOG_FORMAT", "json"),
		LogOutput:     getEnv("LOG_OUTPUT", "stdout"),
		LogFilePath:   getEnv("LOG_FILE_PATH", ""),
		LogMaxSizeMB:  logMaxSizeMB,
		LogMaxBackups: logMaxBackups,
		LogMaxAgeDays: logMaxAgeDays,
		LogSilent:     logSilent,

		// Security settings
		TLSEnabled:     tlsEnabled,
		TLSCertFile:    getEnv("TLS_CERT_FILE", ""),
		TLSKeyFile:     getEnv("TLS_KEY_FILE", ""),
		HSTSMaxAge:     hstsMaxAge,
		CSRFProtection: csrfProtection,
		AuthRequired:   authRequired,

		// CORS settings
		CORSAllowedOrigins: getEnv("CORS_ALLOWED_ORIGINS", "*"),
		CORSAllowedMethods: getEnv("CORS_ALLOWED_METHODS", "GET,POST,PUT,DELETE,OPTIONS"),
		CORSAllowedHeaders: getEnv("CORS_ALLOWED_HEADERS", "Content-Type,Authorization"),
		CORSCredentials:    corsCredentials,

		// Metrics and monitoring
		MetricsEnabled:     metricsEnabled,
		MetricsPort:        getEnv("METRICS_PORT", "9090"),
		PrometheusEnabled:  prometheusEnabled,
		HealthCheckEnabled: healthCheckEnabled,
		HealthCheckPath:    getEnv("HEALTH_CHECK_PATH", "/health"),

		// File upload settings
		MaxFileSizeMB: maxFileSizeMB,
		UploadPath:    getEnv("UPLOAD_PATH", "./uploads"),

		// Circuit breaker settings
		CircuitBreakerTimeout:     circuitBreakerTimeout,
		CircuitBreakerMaxRequests: circuitBreakerMaxRequests,
		CircuitBreakerInterval:    circuitBreakerInterval,
		CircuitBreakerRatio:       circuitBreakerRatio,

		// Graceful shutdown
		GracefulShutdownTimeout: gracefulShutdownTimeout,

		// Testing specific
		TestMode:               testMode,
		CleanupTestData:        cleanupTestData,
		TestDataRetentionHours: testDataRetentionHours,
		MockExternalAPIs:       mockExternalAPIs,
		IntegrationTestEnabled: integrationTestEnabled,
		CoverageEnabled:        coverageEnabled,
		CoverageThreshold:      coverageThreshold,
		TestParallel:           testParallel,
		MaxTestWorkers:         maxTestWorkers,
	}, nil
}

// GetDBConnectionString returns the PostgreSQL connection string
func (c *Config) GetDBConnectionString() string {
	return fmt.Sprintf("host=%s port=%s user=%s password=%s dbname=%s sslmode=disable",
		c.DBHost, c.DBPort, c.DBUser, c.DBPassword, c.DBName)
}

// GetRedisAddress returns the Redis address
func (c *Config) GetRedisAddress() string {
	return fmt.Sprintf("%s:%s", c.RedisHost, c.RedisPort)
}

// Helper function to get environment variable with fallback
func getEnv(key, fallback string) string {
	value, exists := os.LookupEnv(key)
	if !exists {
		return fallback
	}
	return value
}

// Helper function to parse integer environment variables
func parseInt(key string, fallback int) int {
	value, err := strconv.Atoi(getEnv(key, strconv.Itoa(fallback)))
	if err != nil {
		return fallback
	}
	return value
}

// Helper function to parse float environment variables
func parseFloat(key string, fallback float64) float64 {
	value, err := strconv.ParseFloat(getEnv(key, fmt.Sprintf("%f", fallback)), 64)
	if err != nil {
		return fallback
	}
	return value
}

// Helper function to parse boolean environment variables
func parseBool(key string, fallback bool) bool {
	value, err := strconv.ParseBool(getEnv(key, strconv.FormatBool(fallback)))
	if err != nil {
		return fallback
	}
	return value
}

// IsProduction returns true if the environment is production
func (c *Config) IsProduction() bool {
	return c.Environment == EnvironmentProduction
}

// IsDevelopment returns true if the environment is development
func (c *Config) IsDevelopment() bool {
	return c.Environment == EnvironmentDevelopment
}

// IsTesting returns true if the environment is testing
func (c *Config) IsTesting() bool {
	return c.Environment == EnvironmentTesting
}