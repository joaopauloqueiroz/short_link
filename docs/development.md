# Development Guide

## Prerequisites

| Tool | Version | Purpose |
|---|---|---|
| Go | 1.22+ | Runtime and build toolchain |
| Docker | Any | Run Cassandra and Redis locally |
| Docker Compose | v2+ | Orchestrate local services |

## Local Setup

### 1. Start dependencies

```bash
docker-compose up -d
```

This starts:
- **Cassandra** on `localhost:9042`
- **Redis** on `localhost:6379`

Cassandra takes ~60 seconds to fully initialize on first boot. Wait until it's ready before starting the server:

```bash
# Poll until Cassandra responds
docker exec -it shorter-link-cassandra-1 cqlsh -e "describe keyspaces"
```

### 2. Install Go dependencies

```bash
go mod download
```

### 3. Start the server

```bash
go run main.go
```

The server starts on `http://localhost:8080` and runs Cassandra migrations automatically on startup.

## Project Structure

```
shorter-link/
├── main.go              # Entry point — HTTP routes and request handlers
├── database/
│   ├── cassandra.go     # Cassandra client wrapper
│   └── redis.go         # Redis client wrapper and counter initialization
├── migrations/
│   └── cassandra.go     # Keyspace and table DDL migrations
├── shortener/
│   └── shortener.go     # Hashids encode/decode using Base62 alphabet
├── docs/                # Project documentation
├── docker-compose.yml   # Local Cassandra + Redis containers
├── go.mod
└── go.sum
```

## Configuration

All configuration is currently hardcoded in `main.go`. The relevant values:

| Value | Default | Description |
|---|---|---|
| Cassandra host | `localhost` | Cassandra hostname |
| Cassandra port | `9042` | Cassandra native transport port |
| Cassandra keyspace | `shorter_link` | Target keyspace |
| Redis addr | `localhost:6379` | Redis address |
| Redis DB | `0` | Redis database index |
| Server port | `:8080` | HTTP listen address |
| Hashids salt | `mysecret-key-here` | Salt for short code generation |
| Counter seed | `14776336` | Starting value for `url_counter` (NX — only set if key does not exist) |

The counter seed `14776336` is chosen so that Hashids produces a minimum 4-character output for all generated codes.

## Dependencies

| Package | Purpose |
|---|---|
| `github.com/gocql/gocql` | Cassandra driver |
| `github.com/redis/go-redis/v9` | Redis client |
| `github.com/speps/go-hashids/v2` | Short code generation |

## Stopping Services

```bash
docker-compose down
```

To also remove volumes (clears all stored data):

```bash
docker-compose down -v
```
