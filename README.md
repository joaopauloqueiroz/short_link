# Shorter Link

A URL shortener service built with Go, Cassandra, and Redis.

## Architecture

- **Go** — HTTP server using the standard library (`net/http`)
- **Cassandra** — Persistent storage for shortened URLs and click analytics
- **Redis** — Atomic ID generation (`INCR`) and URL caching layer

### How it works

1. A URL is submitted via `POST /shorten`
2. Redis `INCR` generates a unique sequential ID
3. The ID is encoded into a short code using [Hashids](https://hashids.org/) with a Base62 alphabet
4. The mapping is stored in Cassandra
5. On redirect (`GET /shorten/{code}`), Redis cache is checked first, then Cassandra as fallback
6. Click analytics (IP, user-agent, referer, language) are saved asynchronously

## Prerequisites

- [Go 1.22+](https://go.dev/dl/)
- [Docker & Docker Compose](https://docs.docker.com/get-docker/)

## Getting Started

### 1. Start the databases

```bash
docker-compose up -d
```

Wait ~60 seconds for Cassandra to initialize. Verify it's ready:

```bash
docker exec -it cassandra cqlsh -e "describe keyspaces"
```

### 2. Install dependencies

```bash
go mod download
```

### 3. Run the server

```bash
go run main.go
```

The server starts on `http://localhost:8080`.

## API

### Shorten a URL

```bash
curl -X POST http://localhost:8080/shorten \
  -H "Content-Type: application/json" \
  -d '{"url": "https://example.com"}'
```

### Redirect

```bash
curl -L http://localhost:8080/shorten/{code}
```

Returns a `302 Found` redirect to the original URL.

## Project Structure

```
shorter-link/
├── main.go              # Entry point, HTTP routes and handlers
├── database/
│   ├── cassandra.go     # Cassandra connection
│   └── redis.go         # Redis connection
├── migrations/
│   └── cassandra.go     # Keyspace and table creation
├── shortener/
│   └── shortener.go     # Hashids encode/decode (Base62)
├── docker-compose.yml   # Cassandra + Redis containers
├── go.mod
└── go.sum
```

## Documentation

- [Architecture](docs/architecture.md) — system design, data flow, and design decisions
- [API Reference](docs/api.md) — endpoints, request/response format, and error codes
- [Database Schema](docs/database-schema.md) — Cassandra tables, columns, and access patterns
- [Development Guide](docs/development.md) — local setup, project structure, and configuration

## Database Schema

### `urls`

| Column       | Type      | Description            |
|--------------|-----------|------------------------|
| short_code   | TEXT (PK) | Generated short code   |
| original_url | TEXT      | Original long URL      |
| created_at   | TIMESTAMP | Creation timestamp     |

### `clicks`

| Column      | Type      | Description              |
|-------------|-----------|--------------------------|
| short_code  | TEXT (PK) | Short code reference     |
| clicked_at  | TIMESTAMP | Click timestamp (CK)    |
| ip_address  | TEXT      | Client IP address        |
| user_agent  | TEXT      | Browser user-agent       |
| referer     | TEXT      | Referring URL            |
| language    | TEXT      | Accept-Language header   |
| country     | TEXT      | Country (via proxy header)|
