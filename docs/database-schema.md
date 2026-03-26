# Database Schema

Shorter Link uses Apache Cassandra as its persistent store. All tables live in the `shorter_link` keyspace.

## Keyspace

```cql
CREATE KEYSPACE IF NOT EXISTS shorter_link
WITH replication = {'class': 'SimpleStrategy', 'replication_factor': 1};
```

`SimpleStrategy` with `replication_factor: 1` is suitable for single-node development. For production, use `NetworkTopologyStrategy` with a replication factor matching your cluster's availability requirements.

---

## Table: `urls`

Stores the mapping between short codes and their original URLs.

```cql
CREATE TABLE IF NOT EXISTS shorter_link.urls (
    short_code   TEXT PRIMARY KEY,
    original_url TEXT,
    created_at   TIMESTAMP
);
```

### Columns

| Column       | Type      | Description                         |
|---|---|---|
| short_code   | TEXT (PK) | The generated short code (e.g. `xYz4`) |
| original_url | TEXT      | The original long URL               |
| created_at   | TIMESTAMP | UTC timestamp of creation           |

### Access Patterns

| Operation | Query |
|---|---|
| Insert new URL | `INSERT INTO urls (short_code, original_url, created_at) VALUES (?, ?, ?)` |
| Lookup by code | `SELECT original_url FROM urls WHERE short_code = ?` |

---

## Table: `clicks`

Stores time-series click analytics per short code.

```cql
CREATE TABLE IF NOT EXISTS shorter_link.clicks (
    short_code TEXT,
    clicked_at TIMESTAMP,
    ip_address TEXT,
    user_agent TEXT,
    referer    TEXT,
    language   TEXT,
    country    TEXT,
    PRIMARY KEY (short_code, clicked_at)
) WITH CLUSTERING ORDER BY (clicked_at DESC);
```

### Columns

| Column     | Type      | Description                                  |
|---|---|---|
| short_code | TEXT (PK) | Partition key — groups clicks by short code  |
| clicked_at | TIMESTAMP (CK) | Clustering key — orders by most recent first |
| ip_address | TEXT      | Client IP (`X-Forwarded-For` or `RemoteAddr`) |
| user_agent | TEXT      | `User-Agent` header value                    |
| referer    | TEXT      | `Referer` header value                       |
| language   | TEXT      | `Accept-Language` header value               |
| country    | TEXT      | Reserved for future geo-lookup enrichment    |

### Access Patterns

| Operation | Query |
|---|---|
| Record a click | `INSERT INTO clicks (short_code, clicked_at, ip_address, user_agent, referer, language) VALUES (?, ?, ?, ?, ?, ?)` |
| Get recent clicks for a code | `SELECT * FROM clicks WHERE short_code = ?` (returns `clicked_at DESC`) |

### Notes

- Inserts are fire-and-forget — they happen in a goroutine and do not block the redirect.
- The `country` column is present in the schema but not populated by the current implementation.
- Because `clicked_at` is part of the primary key, two clicks at the exact same millisecond for the same short code will overwrite each other (last-write-wins). This is acceptable for analytics at normal traffic volumes.
