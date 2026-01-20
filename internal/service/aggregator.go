package service

import (
	"context"
	"fmt"
	"sync"
	"time"

	"github.com/antigravity/travel-engine/internal/domain"
	"github.com/antigravity/travel-engine/internal/infrastructure/redis"
)

// FlightAggregator handles the logic of querying multiple providers
type FlightAggregator struct {
	providers []domain.AirlineProvider
	cache     *redis.Cache
}

// NewFlightAggregator creates a new instance
func NewFlightAggregator(cache *redis.Cache, providers ...domain.AirlineProvider) *FlightAggregator {
	return &FlightAggregator{
		providers: providers,
		cache:     cache,
	}
}

// AggregateFlights queries all providers in parallel with a hard timeout.
// It returns a channel that streams results as they come in (for internal use) 
// or accumulates them. 
// For this implementation, we'll return a slice but internally use concurrency.
// NOTE: To support streaming to frontend, we probably want to return a channel or take a callback.
// Let's modify this to return a combined result for now as per the initial snippet, 
// but technically for "streaming" we might want to change the signature later.
// However, the prompt asked for "Concurrency Logic: A code snippet using sync.WaitGroup".
// We will stick to the slice return for the core logic, or we can make it return a channel.
// Given the requirement "can we stream the results to the user", let's make this function
// accept a callback or channel to push results to as they arrive.
func (s *FlightAggregator) Search(ctx context.Context, req domain.SearchRequest) []domain.Flight {
	var wg sync.WaitGroup
	resultsCh := make(chan []domain.Flight, len(s.providers))
	
	// We derive a timeout context here to ensure we don't wait forever
	// independent of the parent context if needed, but usually parent has timeout.
	// For "The user must see the first result in under 500ms", we rely on the speed of the fastest provider.
	// We enforce a max 2s timeout for slow providers.
	ctx, cancel := context.WithTimeout(ctx, 2*time.Second)
	defer cancel()

	for _, p := range s.providers {
		wg.Add(1)
		go func(provider domain.AirlineProvider) {
			defer wg.Done()
			
			// Pass the bounded context to the provider
			flights, err := provider.Search(ctx, req)
			if err != nil {
				// Log error but don't fail the entire request
				fmt.Printf("Provider %s failed: %v\n", provider.Name(), err)
				return
			}
			resultsCh <- flights
		}(p)
	}

	// Closer goroutine
	go func() {
		wg.Wait()
		close(resultsCh)
	}()

	// Collect results
	var allFlights []domain.Flight
	for res := range resultsCh {
		allFlights = append(allFlights, res...)
	}

	// 3. Cache Results (Async)
	go func() {
		_ = s.cache.Set(context.Background(), redis.GenerateKey(req), allFlights, 15*time.Minute)
	}()

	return allFlights
}

// SearchStream is a variant that allows streaming results via a channel
func (s *FlightAggregator) SearchStream(ctx context.Context, req domain.SearchRequest, resultStream chan<- domain.Flight) error {
	// 1. Check Cache
	cacheKey := redis.GenerateKey(req)
	if cached, err := s.cache.Get(ctx, cacheKey); err == nil && len(cached) > 0 {
		for _, f := range cached {
			resultStream <- f
		}
		close(resultStream)
		return nil
	}

	var wg sync.WaitGroup
	
	// Max timeout 2s
	ctx, cancel := context.WithTimeout(ctx, 2*time.Second)
	defer cancel()

	for _, p := range s.providers {
		wg.Add(1)
		go func(provider domain.AirlineProvider) {
			defer wg.Done()
			
			flights, err := provider.Search(ctx, req)
			if err != nil {
				fmt.Printf("Provider %s failed: %v\n", provider.Name(), err)
				return
			}
			
			for _, f := range flights {
				select {
				case <-ctx.Done():
					return
				case resultStream <- f:
				}
			}
		}(p)
	}

	wg.Wait()
	close(resultStream)
	return nil
}
