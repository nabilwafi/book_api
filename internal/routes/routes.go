package routes

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/nabil/go_book_api/internal/config"
	"github.com/nabil/go_book_api/internal/handler"
	"github.com/nabil/go_book_api/internal/logger"
	"github.com/nabil/go_book_api/internal/metrics"
	"github.com/nabil/go_book_api/internal/middleware"
	"github.com/nabil/go_book_api/pkg/utils"
)

// RouterDependencies contains all dependencies needed for routing
type RouterDependencies struct {
	UserHandler    *handler.UserHandler
	BookHandler    *handler.BookHandler
	QuoteHandler   *handler.QuoteHandler
	AuthMiddleware *middleware.AuthMiddleware
	RateLimiter    *middleware.RateLimiterMiddleware
	Logger         *logger.Logger
	Metrics        *metrics.Metrics
	Config         *config.Config
}

// SetupRoutes configures all routes for the application
func SetupRoutes(deps *RouterDependencies) *gin.Engine {
	// Initialize Gin router
	router := gin.New()

	// Apply global middleware
	router.Use(middleware.LoggingMiddleware(deps.Logger, deps.Metrics))
	router.Use(middleware.MetricsMiddleware(deps.Metrics))
	router.Use(middleware.ErrorLoggingMiddleware(deps.Logger))
	router.Use(deps.RateLimiter.LimitByIP())

	// API routes
	api := router.Group("/api")

	// Register routes
	RegisterUserRoutes(api, deps.UserHandler, deps.AuthMiddleware)
	RegisterBookRoutes(api, deps.BookHandler, deps.AuthMiddleware)
	RegisterQuoteRoutes(api, deps.QuoteHandler, deps.AuthMiddleware)

	// Health check route
	router.GET("/health", func(c *gin.Context) {
		healthData := gin.H{
			"status":  "ok",
			"message": "Service is running",
		}
		utils.Success(c, "Health check successful", healthData)
	})

	return router
}

// StartServer starts the HTTP server with graceful shutdown
func StartServer(router *gin.Engine, cfg *config.Config) {
	// Configure server with environment-specific timeouts
	srv := &http.Server{
		Addr:           fmt.Sprintf(":%s", cfg.ServerPort),
		Handler:        router,
		ReadTimeout:    time.Duration(cfg.ServerReadTimeout) * time.Second,
		WriteTimeout:   time.Duration(cfg.ServerWriteTimeout) * time.Second,
		IdleTimeout:    time.Duration(cfg.ServerIdleTimeout) * time.Second,
		MaxHeaderBytes: cfg.MaxHeaderBytes,
	}

	// Run server in a goroutine
	go func() {
		log.Printf("🌐 Server starting on port %s (Environment: %s)", cfg.ServerPort, cfg.Environment)
		log.Printf("⚙️  Server timeouts - Read: %ds, Write: %ds, Idle: %ds", 
			cfg.ServerReadTimeout, cfg.ServerWriteTimeout, cfg.ServerIdleTimeout)
		
		// Start server with or without TLS based on configuration
		var err error
		if cfg.TLSEnabled && cfg.TLSCertFile != "" && cfg.TLSKeyFile != "" {
			log.Printf("🔒 Starting HTTPS server with TLS enabled")
			err = srv.ListenAndServeTLS(cfg.TLSCertFile, cfg.TLSKeyFile)
		} else {
			if cfg.IsProduction() {
				log.Println("⚠️  WARNING: Starting HTTP server in production without TLS")
			}
			err = srv.ListenAndServe()
		}
		
		if err != nil && err != http.ErrServerClosed {
			log.Fatalf("❌ Failed to start server: %v", err)
		}
	}()

	// Wait for interrupt signal to gracefully shutdown the server
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit
	log.Println("🛑 Shutting down server...")

	// Create a deadline to wait for with environment-specific timeout
	shutdownTimeout := time.Duration(cfg.GracefulShutdownTimeout) * time.Second
	ctx, cancel := context.WithTimeout(context.Background(), shutdownTimeout)
	defer cancel()

	// Shutdown server
	log.Printf("⏳ Graceful shutdown timeout: %v", shutdownTimeout)
	if err := srv.Shutdown(ctx); err != nil {
		log.Fatalf("❌ Server forced to shutdown: %v", err)
	}

	log.Println("✅ Server exited gracefully")
}