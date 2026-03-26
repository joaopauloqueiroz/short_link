# Architecture

## Overview

Shorter Link is a URL shortener service that maps long URLs to short codes and redirects users on access. It is built with Go's standard library and uses two storage systems with distinct roles.

```
Client
  │
  ▼
HTTP Server (Go :8080)
  │
  ├── POST /shorten ──────────────────────────────────────────────────┐
  │        │                                                           │
  │        ├── Redis INCR (url_counter) → unique sequential ID        │
  │        ├── Hashids encode(ID) → short_code                        │
  │        └── Cassandra INSERT urls(short_code, original_url) ───────┘
  │
  └── GET /shorten/{code}
           │
           ├── [async] Cassandra INSERT clicks (analytics)
           │
           ├── Redis GET {code} ──── HIT ──→ 302 Redirect
           │
           └── Redis MISS → Cassandra SELECT original_url
                               │
                               ├── Redis SET {code} (TTL 24h)
                               └── 302 Redirect
```

## Components

### HTTP Server

Standard `net/http` server listening on `:8080`. Routes are registered with `http.HandleFunc` using Go 1.22+ pattern syntax (method-prefixed patterns like `POST /shorten`).

### Redis

Two responsibilities:

1. **ID generation** — `INCR url_counter` produces a monotonically increasing integer used as the basis for short code generation. The counter is seeded at `14776336` on first start (NX mode), which maps to a minimum 4-character Hashids output.

2. **URL cache** — resolved URLs are cached with a 24-hour TTL to avoid hitting Cassandra on every redirect.

### Cassandra

Two tables in the `shorter_link` keyspace:

- `urls` — primary mapping of `short_code → original_url`, partitioned by `short_code`.
- `clicks` — time-series analytics table, partitioned by `short_code`, clustered by `clicked_at DESC`. Records IP, user-agent, referer, and language per click.

Click inserts happen in a goroutine so they do not block the redirect response.

### Shortener (Hashids)

Short codes are generated using [go-hashids](https://github.com/speps/go-hashids) with a Base62 alphabet (`0-9a-zA-Z`) and a static salt. The input is the integer ID from Redis. This ensures codes are non-sequential and URL-safe without requiring a random search for uniqueness.

## Data Flow

### Shortening a URL

```
POST /shorten  {"url": "https://example.com"}
  1. Redis INCR url_counter  →  nextID (e.g. 14776337)
  2. Hashids.Encode(nextID)  →  "xYz4"
  3. Cassandra INSERT urls (short_code="xYz4", original_url="https://example.com", created_at=now)
  4. Response: "http://localhost:8080/shorten/xYz4"
```

### Redirecting

```
GET /shorten/xYz4
  1. [goroutine] Cassandra INSERT clicks (short_code, timestamp, ip, ua, referer, language)
  2. Redis GET "xYz4"
     - HIT  → HTTP 302 to original_url
     - MISS → Cassandra SELECT original_url WHERE short_code="xYz4"
               → Redis SET "xYz4" original_url EX 86400
               → HTTP 302 to original_url
```

## Design Decisions

| Decision | Rationale |
|---|---|
| Redis INCR for ID generation | Atomic, fast, no coordination needed across app instances |
| Hashids over random strings | Deterministic, reversible, no collision risk, no DB lookup needed to check uniqueness |
| Cassandra for storage | Wide-column model suits both the `urls` lookup pattern and the `clicks` time-series pattern |
| Async click tracking | Redirect latency is not blocked by analytics writes |
| Redis cache with 24h TTL | Hot URLs avoid Cassandra reads; TTL prevents stale data accumulation |
