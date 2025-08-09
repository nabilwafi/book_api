package tests

import (
	"fmt"
	"os"
	"testing"
	"time"

	"github.com/stretchr/testify/suite"
)

// TestConfig holds configuration for test execution
type TestConfig struct {
	DatabaseURL       string
	RedisURL          string
	JWTPrivateKeyPath string
	JWTPublicKeyPath  string
	JWTExpiration     int
	TestTimeout       time.Duration
	CleanupEnabled    bool
	Verbose           bool
}

// DefaultTestConfig returns default test configuration
func DefaultTestConfig() *TestConfig {
	return &TestConfig{
		DatabaseURL:       getEnvOrDefault("TEST_DATABASE_URL", "memory://test.db"),
		RedisURL:          getEnvOrDefault("TEST_REDIS_URL", "redis://localhost:6379/1"),
		JWTPrivateKeyPath: getEnvOrDefault("TEST_JWT_PRIVATE_KEY_PATH", "keys/test_jwt_private_key.pem"),
		JWTPublicKeyPath:  getEnvOrDefault("TEST_JWT_PUBLIC_KEY_PATH", "keys/test_jwt_public_key.pem"),
		JWTExpiration:     24,
		TestTimeout:       30 * time.Second,
		CleanupEnabled:    true,
		Verbose:           getEnvOrDefault("TEST_VERBOSE", "false") == "true",
	}
}

// getEnvOrDefault returns environment variable value or default if not set
func getEnvOrDefault(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}

// TestSuiteRunner provides utilities for running test suites
type TestSuiteRunner struct {
	config *TestConfig
}

// NewTestSuiteRunner creates a new test suite runner
func NewTestSuiteRunner(config *TestConfig) *TestSuiteRunner {
	if config == nil {
		config = DefaultTestConfig()
	}
	return &TestSuiteRunner{
		config: config,
	}
}

// RunSuite runs a test suite with proper setup and teardown
func (r *TestSuiteRunner) RunSuite(t *testing.T, testSuite suite.TestingSuite) {
	// Set test timeout
	if r.config.TestTimeout > 0 {
		// Note: In Go 1.14+, you can use t.Deadline() to check if timeout is set
		// For now, we'll just document the expected timeout
		t.Logf("Test timeout set to: %v", r.config.TestTimeout)
	}

	// Enable verbose logging if configured
	if r.config.Verbose {
		t.Logf("Running test suite in verbose mode")
	}

	// Run the test suite
	suite.Run(t, testSuite)

	// Cleanup if enabled
	if r.config.CleanupEnabled {
		t.Logf("Test cleanup completed")
	}
}

// TestEnvironment provides utilities for test environment setup
type TestEnvironment struct {
	config *TestConfig
}

// NewTestEnvironment creates a new test environment
func NewTestEnvironment(config *TestConfig) *TestEnvironment {
	if config == nil {
		config = DefaultTestConfig()
	}
	return &TestEnvironment{
		config: config,
	}
}

// Setup prepares the test environment
func (e *TestEnvironment) Setup() error {
	// Set environment variables for testing
	os.Setenv("GIN_MODE", "test")
	os.Setenv("JWT_PRIVATE_KEY_PATH", e.config.JWTPrivateKeyPath)
	os.Setenv("JWT_PUBLIC_KEY_PATH", e.config.JWTPublicKeyPath)
	os.Setenv("DATABASE_URL", e.config.DatabaseURL)
	os.Setenv("REDIS_URL", e.config.RedisURL)

	return nil
}

// Cleanup cleans up the test environment
func (e *TestEnvironment) Cleanup() error {
	// Clean up test data, close connections, etc.
	// This is where you would clean up any test artifacts
	return nil
}

// TestCategories defines different categories of tests
type TestCategory string

const (
	UnitTests        TestCategory = "unit"
	IntegrationTests TestCategory = "integration"
	E2ETests         TestCategory = "e2e"
	BenchmarkTests   TestCategory = "benchmark"
	LoadTests        TestCategory = "load"
)

// TestFilter allows filtering tests by category
type TestFilter struct {
	Categories []TestCategory
	Tags       []string
	SkipSlow   bool
}

// ShouldRun determines if a test should run based on the filter
func (f *TestFilter) ShouldRun(category TestCategory, tags []string) bool {
	// Check category filter
	if len(f.Categories) > 0 {
		found := false
		for _, cat := range f.Categories {
			if cat == category {
				found = true
				break
			}
		}
		if !found {
			return false
		}
	}

	// Check tag filter
	if len(f.Tags) > 0 {
		found := false
		for _, filterTag := range f.Tags {
			for _, testTag := range tags {
				if filterTag == testTag {
					found = true
					break
				}
			}
			if found {
				break
			}
		}
		if !found {
			return false
		}
	}

	// Check slow test filter
	if f.SkipSlow {
		for _, tag := range tags {
			if tag == "slow" {
				return false
			}
		}
	}

	return true
}

// TestReporter provides test reporting utilities
type TestReporter struct {
	config *TestConfig
}

// NewTestReporter creates a new test reporter
func NewTestReporter(config *TestConfig) *TestReporter {
	if config == nil {
		config = DefaultTestConfig()
	}
	return &TestReporter{
		config: config,
	}
}

// ReportTestStart logs the start of a test
func (r *TestReporter) ReportTestStart(t *testing.T, testName string) {
	if r.config.Verbose {
		t.Logf("Starting test: %s", testName)
	}
}

// ReportTestEnd logs the end of a test
func (r *TestReporter) ReportTestEnd(t *testing.T, testName string, duration time.Duration) {
	if r.config.Verbose {
		t.Logf("Completed test: %s (duration: %v)", testName, duration)
	}
}

// ReportTestFailure logs test failure details
func (r *TestReporter) ReportTestFailure(t *testing.T, testName string, err error) {
	t.Logf("Test failed: %s - Error: %v", testName, err)
}

// TestDataManager provides utilities for managing test data
type TestDataManager struct {
	config *TestConfig
}

// NewTestDataManager creates a new test data manager
func NewTestDataManager(config *TestConfig) *TestDataManager {
	if config == nil {
		config = DefaultTestConfig()
	}
	return &TestDataManager{
		config: config,
	}
}

// CreateTestData creates test data for a specific test
func (m *TestDataManager) CreateTestData(testName string) error {
	// This would create test-specific data
	// For example, seed database with test data
	return nil
}

// CleanupTestData cleans up test data after a test
func (m *TestDataManager) CleanupTestData(testName string) error {
	// This would clean up test-specific data
	// For example, remove test data from database
	return nil
}

// TestMetrics provides utilities for collecting test metrics
type TestMetrics struct {
	StartTime    time.Time
	EndTime      time.Time
	TestsRun     int
	TestsPassed  int
	TestsFailed  int
	TestsSkipped int
}

// NewTestMetrics creates a new test metrics collector
func NewTestMetrics() *TestMetrics {
	return &TestMetrics{
		StartTime: time.Now(),
	}
}

// RecordTestResult records the result of a test
func (m *TestMetrics) RecordTestResult(passed bool, skipped bool) {
	m.TestsRun++
	if skipped {
		m.TestsSkipped++
	} else if passed {
		m.TestsPassed++
	} else {
		m.TestsFailed++
	}
}

// Finalize finalizes the metrics collection
func (m *TestMetrics) Finalize() {
	m.EndTime = time.Now()
}

// Duration returns the total test execution duration
func (m *TestMetrics) Duration() time.Duration {
	return m.EndTime.Sub(m.StartTime)
}

// SuccessRate returns the test success rate as a percentage
func (m *TestMetrics) SuccessRate() float64 {
	if m.TestsRun == 0 {
		return 0
	}
	return float64(m.TestsPassed) / float64(m.TestsRun) * 100
}

// Report returns a formatted test metrics report
func (m *TestMetrics) Report() string {
	return fmt.Sprintf(
		"Test Results: %d run, %d passed, %d failed, %d skipped (%.2f%% success rate) in %v",
		m.TestsRun, m.TestsPassed, m.TestsFailed, m.TestsSkipped, m.SuccessRate(), m.Duration(),
	)
}