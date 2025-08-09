package service

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"

	"github.com/redis/go-redis/v9"
	"github.com/nabil/go_book_api/internal/dto"
	"github.com/nabil/go_book_api/internal/model"
	"github.com/nabil/go_book_api/pkg/utils"
	"github.com/sony/gobreaker"
)

// QuoteService defines the interface for quote service operations
type QuoteService interface {
	GetRandomQuote(ctx context.Context) (*dto.QuoteResponse, error)
}

// quoteService implements QuoteService interface
type quoteService struct {
	apiURL         string
	cacheService   *utils.CacheService
	circuitBreaker *gobreaker.CircuitBreaker
}

// NewQuoteService creates a new quote service with circuit breaker and Redis cache
func NewQuoteService(apiURL string, redisClient *redis.Client, cacheExpirationMins int) QuoteService {
	// Configure circuit breaker
	cb := gobreaker.NewCircuitBreaker(gobreaker.Settings{
		Name:        "quotes-api",
		MaxRequests: 5,                      // Maximum number of requests allowed when the circuit breaker is half-open
		Interval:    time.Minute,            // Cyclic period of the closed state
		Timeout:     time.Minute * 2,        // Time after which the circuit breaker switches from open to half-open
		ReadyToTrip: func(counts gobreaker.Counts) bool {
			failureRatio := float64(counts.TotalFailures) / float64(counts.Requests)
			return counts.Requests >= 3 && failureRatio >= 0.6 // Trip when failure ratio is 60% or more after at least 3 requests
		},
		OnStateChange: func(name string, from gobreaker.State, to gobreaker.State) {
			fmt.Printf("Circuit breaker '%s' changed from '%s' to '%s'\n", name, from, to)
		},
	})

	// Create cache service with proper nil handling
	var cacheClient utils.CacheClient
	if redisClient != nil {
		cacheClient = redisClient
	}
	cacheService := utils.NewCacheService(cacheClient, time.Duration(cacheExpirationMins)*time.Minute)

	return &quoteService{
		apiURL:         apiURL,
		cacheService:   cacheService,
		circuitBreaker: cb,
	}
}

// GetRandomQuote retrieves a random quote from the third-party API
func (s *quoteService) GetRandomQuote(ctx context.Context) (*dto.QuoteResponse, error) {
	// Try to get quote from cache first
	cacheKey := "random_quote"
	var cachedQuote model.Quote
	err := s.cacheService.Get(ctx, cacheKey, &cachedQuote)
	if err == nil {
		// Return quote from cache
		return &dto.QuoteResponse{
			Quote: dto.QuoteData{
				ID:        cachedQuote.ID,
				Content:   cachedQuote.Content,
				Author:    cachedQuote.Author,
				Tags:      cachedQuote.Tags,
				Length:    cachedQuote.Length,
				DateAdded: cachedQuote.DateAdded,
			},
			Cached: true,
		}, nil
	}

	// If not in cache, fetch from API using circuit breaker
	quote, err := s.fetchQuoteWithCircuitBreaker()
	if err != nil {
		return nil, err
	}

	// Store in cache for future requests
	s.cacheService.Set(ctx, cacheKey, quote)

	return &dto.QuoteResponse{
		Quote: dto.QuoteData{
			ID:        quote.ID,
			Content:   quote.Content,
			Author:    quote.Author,
			Tags:      quote.Tags,
			Length:    quote.Length,
			DateAdded: quote.DateAdded,
		},
		Cached: false,
	}, nil
}

// fetchQuoteWithCircuitBreaker fetches a quote from the API using circuit breaker
func (s *quoteService) fetchQuoteWithCircuitBreaker() (*model.Quote, error) {
	result, err := s.circuitBreaker.Execute(func() (interface{}, error) {
		return s.fetchQuoteFromAPI()
	})

	if err != nil {
		return nil, fmt.Errorf("circuit breaker error: %w", err)
	}

	return result.(*model.Quote), nil
}

// fetchQuoteFromAPI fetches a quote directly from the API
func (s *quoteService) fetchQuoteFromAPI() (*model.Quote, error) {
	// Create request to the quotes API
	req, err := http.NewRequest("GET", fmt.Sprintf("%s/random", s.apiURL), nil)
	if err != nil {
		return nil, err
	}

	// Set headers
	req.Header.Set("Accept", "application/json")

	// Send request
	client := &http.Client{Timeout: 10 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	// Check response status
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("API returned non-200 status: %d", resp.StatusCode)
	}

	// Read response body
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}

	// Parse JSON response
	var quote model.Quote
	err = json.Unmarshal(body, &quote)
	if err != nil {
		return nil, err
	}

	return &quote, nil
}