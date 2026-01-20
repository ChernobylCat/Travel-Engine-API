# Travel-Engine-API

> **White Cassini** - High-performance flight meta-search engine backend.

---

**Travel-Engine-API** (White Cassini) is a Go-based flight aggregation engine implementing the Fan-Out/Fan-In pattern to query multiple providers concurrently. It uses Redis for Stale-While-Revalidate caching.

## 🏗 Architecture

- **Aggregator**    : Concurrent queries to airline providers (Fan-Out).
- **Cache**         : Redis for caching search results (SWR).
- **Stream**        : Real-time result streaming via Go channels.

## 🛠 Tech Stack

- **Language**      : Go 1.21+
- **Framework**     : Echo v4
- **Cache**         : Redis
- **Concurrency**   : `sync.WaitGroup`, Channels

## 🚀 Getting Started

```bash
# Install deps
go mod tidy

# Run server
go run ./cmd/api

# Test Search
curl "http://localhost:8080/search?from=CGK&to=DPS"
```

## 📄 License
MIT
