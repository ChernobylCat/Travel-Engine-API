# White Cassini - Travel Engine API

A high-performance Go-based flight aggregation engine that queries multiple airline providers in parallel with intelligent caching.

## Features

- **Fan-Out/Fan-In Pattern**: Query multiple airline providers concurrently
- **Redis Caching**: SWR (Stale-While-Revalidate) caching with 15min TTL
- **Streaming Support**: Real-time result streaming via channels
- **2s Hard Timeout**: Graceful degradation for slow providers

## Architecture

```
┌─────────────┐     ┌──────────────────┐     ┌─────────────────┐
│  HTTP API   │────▶│ FlightAggregator │────▶│ AirlineProvider │
└─────────────┘     └──────────────────┘     └─────────────────┘
                           │                         ▲
                           ▼                         │
                    ┌─────────────┐          ┌───────┴───────┐
                    │ Redis Cache │          │ Multiple APIs │
                    └─────────────┘          └───────────────┘
```

## Quick Start

```bash
# Install dependencies
go mod tidy

# Run the server
go run ./cmd/api

# Search flights
curl "http://localhost:8080/search?from=CGK&to=DPS&date=2024-03-15"
```

## Tech Stack

- **Go 1.21+** with sync.WaitGroup concurrency
- **Echo v4** for HTTP routing
- **go-redis/v9** for caching
