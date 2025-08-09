package logger

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"github.com/elastic/go-elasticsearch/v8"
	"github.com/elastic/go-elasticsearch/v8/esapi"
	"github.com/sirupsen/logrus"
)

// ElasticsearchHook is a logrus hook for sending logs to Elasticsearch
type ElasticsearchHook struct {
	client *elasticsearch.Client
	index  string
}

// Logger wraps logrus with Elasticsearch integration
type Logger struct {
	*logrus.Logger
	esHook *ElasticsearchHook
}

// LogEntry represents a structured log entry for Elasticsearch
type LogEntry struct {
	Timestamp   time.Time              `json:"@timestamp"`
	Level       string                 `json:"level"`
	Message     string                 `json:"message"`
	Service     string                 `json:"service"`
	Method      string                 `json:"method,omitempty"`
	Path        string                 `json:"path,omitempty"`
	StatusCode  int                    `json:"status_code,omitempty"`
	Duration    float64                `json:"duration_ms,omitempty"`
	QueryTime   float64                `json:"query_time_ms,omitempty"`
	UserID      string                 `json:"user_id,omitempty"`
	IP          string                 `json:"ip,omitempty"`
	UserAgent   string                 `json:"user_agent,omitempty"`
	Error       string                 `json:"error,omitempty"`
	Fields      map[string]interface{} `json:"fields,omitempty"`
}

// NewLogger creates a new logger instance with Elasticsearch integration
func NewLogger(elasticsearchURL, index, level, format string) (*Logger, error) {
	// Create Elasticsearch client
	cfg := elasticsearch.Config{
		Addresses: []string{elasticsearchURL},
	}
	esClient, err := elasticsearch.NewClient(cfg)
	if err != nil {
		return nil, fmt.Errorf("failed to create Elasticsearch client: %w", err)
	}

	// Create Elasticsearch hook
	esHook := &ElasticsearchHook{
		client: esClient,
		index:  index,
	}

	// Create logrus logger
	logger := logrus.New()

	// Set log level
	logLevel, err := logrus.ParseLevel(level)
	if err != nil {
		logLevel = logrus.InfoLevel
	}
	logger.SetLevel(logLevel)

	// Set log format
	if format == "json" {
		logger.SetFormatter(&logrus.JSONFormatter{
			TimestampFormat: time.RFC3339,
		})
	} else {
		logger.SetFormatter(&logrus.TextFormatter{
			FullTimestamp:   true,
			TimestampFormat: time.RFC3339,
		})
	}

	// Add Elasticsearch hook
	logger.AddHook(esHook)

	return &Logger{
		Logger: logger,
		esHook: esHook,
	}, nil
}

// Levels returns the log levels that this hook will fire for
func (hook *ElasticsearchHook) Levels() []logrus.Level {
	return logrus.AllLevels
}

// Fire sends the log entry to Elasticsearch
func (hook *ElasticsearchHook) Fire(entry *logrus.Entry) error {
	// Create log entry for Elasticsearch
	logEntry := LogEntry{
		Timestamp: entry.Time,
		Level:     entry.Level.String(),
		Message:   entry.Message,
		Service:   "go-circuit-breaker",
		Fields:    make(map[string]interface{}),
	}

	// Add fields from logrus entry
	for key, value := range entry.Data {
		switch key {
		case "method":
			logEntry.Method = fmt.Sprintf("%v", value)
		case "path":
			logEntry.Path = fmt.Sprintf("%v", value)
		case "status_code":
			if statusCode, ok := value.(int); ok {
				logEntry.StatusCode = statusCode
			}
		case "duration_ms":
			if duration, ok := value.(float64); ok {
				logEntry.Duration = duration
			}
		case "query_time_ms":
			if queryTime, ok := value.(float64); ok {
				logEntry.QueryTime = queryTime
			}
		case "user_id":
			logEntry.UserID = fmt.Sprintf("%v", value)
		case "ip":
			logEntry.IP = fmt.Sprintf("%v", value)
		case "user_agent":
			logEntry.UserAgent = fmt.Sprintf("%v", value)
		case "error":
			logEntry.Error = fmt.Sprintf("%v", value)
		default:
			logEntry.Fields[key] = value
		}
	}

	// Convert to JSON
	document, err := json.Marshal(logEntry)
	if err != nil {
		return err
	}

	// Send to Elasticsearch
	req := esapi.IndexRequest{
		Index: hook.index,
		Body:  bytes.NewReader(document),
	}

	// Execute the request (fire and forget)
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		
		res, err := req.Do(ctx, hook.client)
		if err != nil {
			// Log error to stderr but don't fail the original log
			fmt.Printf("Failed to send log to Elasticsearch: %v\n", err)
			return
		}
		defer res.Body.Close()
		
		if res.IsError() {
			fmt.Printf("Elasticsearch error: %s\n", res.String())
		}
	}()

	return nil
}

// LogAPIRequest logs API request details
func (l *Logger) LogAPIRequest(method, path, ip, userAgent string, userID interface{}, statusCode int, duration time.Duration) {
	fields := logrus.Fields{
		"method":      method,
		"path":        path,
		"ip":          ip,
		"user_agent":  userAgent,
		"status_code": statusCode,
		"duration_ms": float64(duration.Nanoseconds()) / 1e6,
	}

	if userID != nil {
		fields["user_id"] = fmt.Sprintf("%v", userID)
	}

	l.WithFields(fields).Info("API request processed")
}

// LogQueryTime logs database query execution time
func (l *Logger) LogQueryTime(query string, duration time.Duration, err error) {
	fields := logrus.Fields{
		"query":         strings.ReplaceAll(query, "\n", " "),
		"query_time_ms": float64(duration.Nanoseconds()) / 1e6,
	}

	if err != nil {
		fields["error"] = err.Error()
		l.WithFields(fields).Error("Database query failed")
	} else {
		l.WithFields(fields).Debug("Database query executed")
	}
}

// LogError logs error with context
func (l *Logger) LogError(err error, context string, fields map[string]interface{}) {
	logFields := logrus.Fields{
		"error":   err.Error(),
		"context": context,
	}

	for k, v := range fields {
		logFields[k] = v
	}

	l.WithFields(logFields).Error("Error occurred")
}