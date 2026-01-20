package main

import (
	"context"
	"fmt"
	"math/rand"
	"net/http"
	"time"

	"github.com/labstack/echo/v4"
	"github.com/labstack/echo/v4/middleware"

	"github.com/antigravity/travel-engine/internal/domain"
	"github.com/antigravity/travel-engine/internal/infrastructure/redis"
	"github.com/antigravity/travel-engine/internal/service"
)

// MockProvider implements AirlineProvider
type MockProvider struct {
	name      string
	latency   time.Duration
	failRate  float64
}

func (m *MockProvider) Name() string { return m.name }

func (m *MockProvider) Search(ctx context.Context, req domain.SearchRequest) ([]domain.Flight, error) {
	select {
	case <-time.After(m.latency):
		// Simulate completion
	case <-ctx.Done():
		return nil, ctx.Err()
	}

	// Simulate random failure
	if rand.Float64() < m.failRate {
		return nil, fmt.Errorf("random provider error")
	}

	// Return dummy data
	return []domain.Flight{
		{
			ID:           fmt.Sprintf("%s-%d", m.name, rand.Intn(1000)),
			AirlineCode:  m.name,
			FlightNumber: fmt.Sprintf("%s-%03d", m.name[:2], rand.Intn(999)),
			Departure:    time.Now().Add(24 * time.Hour),
			Arrival:      time.Now().Add(26 * time.Hour),
			Price:        float64(rand.Intn(500) + 100),
			Currency:     "USD",
			Duration:     "2h",
		},
	}, nil
}

func main() {
	e := echo.New()
	e.Use(middleware.Logger())
	e.Use(middleware.Recover())
	e.Use(middleware.CORS())

	// Initialize Redis
	// Assuming Redis is running on localhost:6379
	rdb := redis.NewCache("localhost:6379")

	// Initialize Aggregator with some mock providers
	// We make one fast, one slow, one flakky
	aggregator := service.NewFlightAggregator(rdb,
		&MockProvider{name: "Garuda", latency: 100 * time.Millisecond},          // Fast
		&MockProvider{name: "Garuda", latency: 100 * time.Millisecond},          // Fast
		&MockProvider{name: "LionAir", latency: 1500 * time.Millisecond},        // Medium
		&MockProvider{name: "Emirates", latency: 2500 * time.Millisecond},       // Too Slow (should timeout)
		&MockProvider{name: "SingaporeAir", latency: 50 * time.Millisecond},     // Super Fast
		&MockProvider{name: "Qantas", latency: 400 * time.Millisecond},          // Normal
	)

	// API Endpoint for standard JSON response
	e.GET("/search", func(c echo.Context) error {
		req := domain.SearchRequest{
			From: c.QueryParam("from"),
			To:   c.QueryParam("to"),
			Date: c.QueryParam("date"),
		}

		ctx := c.Request().Context()
		flights := aggregator.Search(ctx, req)
		return c.JSON(http.StatusOK, flights)
	})

	// API Endpoint for SSE (Server-Sent Events) Streaming
	e.GET("/stream-search", func(c echo.Context) error {
		req := domain.SearchRequest{
			From: c.QueryParam("from"),
			To:   c.QueryParam("to"),
			Date: c.QueryParam("date"),
		}

		c.Response().Header().Set(echo.HeaderContentType, "text/event-stream")
		c.Response().Header().Set(echo.HeaderCacheControl, "no-cache")
		c.Response().Header().Set(echo.HeaderConnection, "keep-alive")

		resultStream := make(chan domain.Flight)
		ctx := c.Request().Context()

		// Start search in background pushing to channel
		go func() {
			_ = aggregator.SearchStream(ctx, req, resultStream)
		}()

		enc :=  c.Response() // Response implements http.Flusher
		
		for flight := range resultStream {
			// Write SSE format: "data: {JSON}\n\n"
			if _, err := fmt.Fprintf(enc, "data: {\"id\": \"%s\", \"price\": %.2f, \"airline\": \"%s\"}\n\n", flight.ID, flight.Price, flight.AirlineCode); err != nil {
				return err
			}
			c.Response().Flush()
		}
		
		// End of stream
		fmt.Fprintf(enc, "data: [DONE]\n\n")
		c.Response().Flush()

		return nil
	})

	e.Logger.Fatal(e.Start(":8080"))
}
