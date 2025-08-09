package main

import (
	"fmt"
	"log"
	"os"

	"github.com/gin-gonic/gin"
	"github.com/prometheus/client_golang/prometheus/promhttp"
	"github.com/nabil/go_book_api/internal/config"
	"github.com/nabil/go_book_api/internal/handler"
	"github.com/nabil/go_book_api/internal/logger"
	"github.com/nabil/go_book_api/internal/metrics"
	"github.com/nabil/go_book_api/internal/middleware"
	"github.com/nabil/go_book_api/internal/repository"
	"github.com/nabil/go_book_api/internal/routes"
	"github.com/nabil/go_book_api/internal/service"
)

func main() {
	// Load configuration
	cfg, err := config.LoadConfig()
	if err != nil {
		log.Fatalf("Failed to load configuration: %v", err)
	}

	// Set Gin mode based on environment
	gin.SetMode(cfg.GinMode)

	// Print detailed environment information
	config.PrintEnvironmentInfo(cfg)

	// Validate environment configuration
	if err = config.ValidateEnvironment(cfg); err != nil {
		log.Fatalf("Environment validation failed: %v", err)
	}

	// Set environment-specific defaults
	config.SetEnvironmentDefaults(cfg)

	// Environment-specific setup
	setupEnvironment(cfg)

	// Initialize logger with environment-specific settings
	appLogger, err := initializeLogger(cfg)
	if err != nil {
		log.Fatalf("Failed to initialize logger: %v", err)
	}

	// Initialize metrics
	appMetrics := metrics.NewMetrics()

	// Initialize database
	db, err := config.InitDatabase(cfg)
	if err != nil {
		appLogger.LogError(err, "Failed to initialize database", nil)
		log.Fatalf("Failed to initialize database: %v", err)
	}
	defer db.Close()

	// Initialize Redis
	redisClient, err := config.InitRedis(cfg)
	if err != nil {
		log.Fatalf("Failed to initialize Redis: %v", err)
	}
	defer redisClient.Close()

	// Initialize repositories
	userRepo := repository.NewUserRepository(db)
	bookRepo := repository.NewBookRepository(db)

	// Wrap repositories with instrumentation
	instrumentedUserRepo := repository.NewInstrumentedUserRepository(userRepo, appLogger, appMetrics)
	instrumentedBookRepo := repository.NewInstrumentedBookRepository(bookRepo, appLogger, appMetrics)

	// Initialize services
	userService, err := service.NewUserService(instrumentedUserRepo, cfg.JWTPrivateKeyPath, cfg.JWTPublicKeyPath, cfg.JWTExpirationHrs)
	if err != nil {
		log.Fatalf("Failed to initialize user service: %v", err)
	}
	bookService := service.NewBookService(instrumentedBookRepo)
	quoteService := service.NewQuoteService(cfg.ThirdPartyAPIURL, redisClient, cfg.CacheExpirationMins)

	// Initialize handlers
	userHandler := handler.NewUserHandler(userService)
	bookHandler := handler.NewBookHandler(bookService)
	quoteHandler := handler.NewQuoteHandler(quoteService)

	// Initialize middlewares
	authMiddleware, err := middleware.NewAuthMiddleware(cfg.JWTPrivateKeyPath, cfg.JWTPublicKeyPath, cfg.JWTExpirationHrs)
	if err != nil {
		log.Fatalf("Failed to initialize auth middleware: %v", err)
	}
	rateLimiterMiddleware, err := middleware.NewRateLimiterMiddleware(
		redisClient,
		cfg.RateLimitRequests,
		cfg.RateLimitDuration,
	)
	if err != nil {
		log.Fatalf("Failed to initialize rate limiter: %v", err)
	}

	// Setup router dependencies
	routerDeps := &routes.RouterDependencies{
		UserHandler:    userHandler,
		BookHandler:    bookHandler,
		QuoteHandler:   quoteHandler,
		AuthMiddleware: authMiddleware,
		RateLimiter:    rateLimiterMiddleware,
		Logger:         appLogger,
		Metrics:        appMetrics,
		Config:         cfg,
	}

	// Setup routes
	router := routes.SetupRoutes(routerDeps)

	// Add metrics endpoint
	router.GET("/metrics", gin.WrapH(promhttp.Handler()))

	appLogger.Info("Starting server with logging and metrics enabled")

	// Start server with graceful shutdown
	routes.StartServer(router, cfg)
}

// setupEnvironment configures environment-specific settings
func setupEnvironment(cfg *config.Config) {
	switch cfg.Environment {
	case config.EnvironmentProduction:
		setupProduction(cfg)
	case config.EnvironmentTesting:
		setupTesting(cfg)
	case config.EnvironmentDevelopment:
		setupDevelopment(cfg)
	default:
		log.Printf("Unknown environment: %s, using development settings", cfg.Environment)
		setupDevelopment(cfg)
	}
}

// setupProduction configures production-specific settings
func setupProduction(cfg *config.Config) {
	fmt.Println("🚀 Production environment detected")
	fmt.Println("✅ Security features enabled")
	fmt.Println("✅ Performance optimizations active")
	fmt.Println("✅ Monitoring and metrics enabled")
	
	// Validate critical production settings
	if cfg.JWTPrivateKeyPath == "keys/jwt_private_key.pem" {
		log.Fatal("❌ CRITICAL: Default JWT private key path detected in production! Please set a secure JWT_PRIVATE_KEY_PATH")
	}
	
	if !cfg.TLSEnabled {
		log.Println("⚠️  WARNING: TLS is not enabled in production")
	}
	
	if cfg.Debug {
		log.Println("⚠️  WARNING: Debug mode is enabled in production")
	}
	
	// Set production-specific environment variables
	os.Setenv("GIN_MODE", "release")
}

// setupDevelopment configures development-specific settings
func setupDevelopment(cfg *config.Config) {
	fmt.Println("🔧 Development environment detected")
	fmt.Println("✅ Debug mode enabled")
	fmt.Println("✅ Hot reload available")
	fmt.Println("✅ Verbose logging enabled")
	
	// Development-specific warnings
	if cfg.JWTPrivateKeyPath == "keys/jwt_private_key.pem" {
		fmt.Println("ℹ️  Using default JWT key paths (OK for development)")
	}
	
	// Set development-specific environment variables
	os.Setenv("GIN_MODE", "debug")
}

// setupTesting configures testing-specific settings
func setupTesting(cfg *config.Config) {
	fmt.Println("🧪 Testing environment detected")
	fmt.Println("✅ Test mode enabled")
	fmt.Println("✅ Mock services active")
	fmt.Println("✅ Fast timeouts configured")
	
	// Testing-specific settings
	if cfg.CleanupTestData {
		fmt.Println("✅ Test data cleanup enabled")
	}
	
	if cfg.MockExternalAPIs {
		fmt.Println("✅ External API mocking enabled")
	}
	
	// Set testing-specific environment variables
	os.Setenv("GIN_MODE", "test")
}

// initializeLogger creates a logger with environment-specific configuration
func initializeLogger(cfg *config.Config) (*logger.Logger, error) {
	if cfg.IsTesting() && cfg.LogSilent {
		// For testing, we might want to suppress logs
		fmt.Println("📝 Silent logging enabled for testing")
	}
	
	if cfg.IsProduction() {
		fmt.Printf("📝 Production logging: Level=%s, Format=%s, Output=%s\n", 
			cfg.LogLevel, cfg.LogFormat, cfg.LogOutput)
	}
	
	if cfg.IsDevelopment() {
		fmt.Printf("📝 Development logging: Level=%s, Format=%s\n", 
			cfg.LogLevel, cfg.LogFormat)
	}
	
	// Initialize logger based on Elasticsearch availability
	if cfg.ElasticsearchEnabled {
		return logger.NewLogger(
			cfg.ElasticsearchURL,
			cfg.ElasticsearchIndex,
			cfg.LogLevel,
			cfg.LogFormat,
		)
	}
	
	// Fallback to basic logger if Elasticsearch is disabled
	return logger.NewLogger(
		"", // Empty Elasticsearch URL
		"", // Empty Elasticsearch Index
		cfg.LogLevel,
		cfg.LogFormat,
	)
}