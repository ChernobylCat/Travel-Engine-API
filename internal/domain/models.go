package domain

import (
	"context"
	"time"
)

// Flight represents the normalized data structure
type Flight struct {
	ID           string    `json:"id"`
	AirlineCode  string    `json:"airline_code"`
	FlightNumber string    `json:"flight_number"`
	Departure    time.Time `json:"departure"`
	Arrival      time.Time `json:"arrival"`
	Price        float64   `json:"price"`
	Currency     string    `json:"currency"`
	Duration     string    `json:"duration"` // ISO 8601 duration
}

// SearchRequest carries the query parameters
type SearchRequest struct {
	From string
	To   string
	Date string // YYYY-MM-DD
}

// AirlineProvider is the contract for all external airline adapters
type AirlineProvider interface {
	// Name returns the provider name (e.g., "Garuda", "LionAir")
	Name() string
	
	// Search performs the actual HTTP request to the 3rd party
	// Context is used for timeout cancellation.
	Search(ctx context.Context, req SearchRequest) ([]Flight, error)
}
