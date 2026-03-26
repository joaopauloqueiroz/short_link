# API Reference

Base URL: `http://localhost:8080`

---

## POST /shorten

Shortens a long URL and returns the short link.

### Request

**Headers**

| Header       | Value            | Required |
|---|---|---|
| Content-Type | application/json | Yes      |

**Body**

```json
{
  "url": "https://example.com/some/very/long/path"
}
```

| Field | Type   | Description          |
|---|---|---|
| url   | string | The URL to shorten   |

### Response

**200 OK**

```
URL shorted: http://localhost:8080/shorten/xYz4
```

Plain text response containing the shortened URL.

### Example

```bash
curl -X POST http://localhost:8080/shorten \
  -H "Content-Type: application/json" \
  -d '{"url": "https://github.com/user/repository/blob/main/README.md"}'
```

```
URL shorted: http://localhost:8080/shorten/xYz4
```

---

## GET /shorten/{code}

Resolves a short code and redirects to the original URL. Also records click analytics.

### Path Parameters

| Parameter | Type   | Description              |
|---|---|---|
| code      | string | The short code to resolve |

### Response

**302 Found**

Redirects to the original URL.

**404 Not Found**

Returned when the short code does not exist.

```
URL not found
```

### Analytics Captured

Every successful redirect records the following data asynchronously:

| Field      | Source                       |
|---|---|
| ip_address | `X-Forwarded-For` header, or `RemoteAddr` |
| user_agent | `User-Agent` header          |
| referer    | `Referer` header             |
| language   | `Accept-Language` header     |
| clicked_at | Server timestamp             |

### Example

```bash
# Follow redirect
curl -L http://localhost:8080/shorten/xYz4

# Inspect redirect without following
curl -v http://localhost:8080/shorten/xYz4
```

```
< HTTP/1.1 302 Found
< Location: https://github.com/user/repository/blob/main/README.md
```

---

## Error Reference

| Status | Condition                    |
|---|---|
| 400    | Request body is malformed or missing |
| 404    | Short code not found in storage      |
| 500    | Failed to generate ID (Redis unavailable) |
