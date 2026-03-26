package main

import (
	"context"
	"encoding/json"
	"log"
	"log/slog"
	"net"
	"net/http"
	"net/url"
	"os"
	"shorter-link/database"
	"shorter-link/migrations"
	"shorter-link/shortener"
	"strconv"
	"time"
)

func getEnv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}

func main() {
	cassandraHost := getEnv("CASSANDRA_HOST", "localhost")
	cassandraPort := 9042
	if p, err := strconv.Atoi(getEnv("CASSANDRA_PORT", "9042")); err == nil {
		cassandraPort = p
	}
	redisAddr := getEnv("REDIS_ADDR", "localhost:6379")
	redisPassword := getEnv("REDIS_PASSWORD", "")
	baseURL := getEnv("BASE_URL", "http://localhost:8080")

	if err := migrations.RunCassandraMigrations(cassandraHost, cassandraPort); err != nil {
		log.Fatalf("migration error: %s", err)
	}

	cassandra, err := database.NewCassandra(cassandraHost, cassandraPort, "shorter_link")
	if err != nil {
		log.Fatalf("cassandra error: %s", err)
	}
	defer cassandra.Close()

	redis, err := database.NewRedis(redisAddr, redisPassword, 0)
	if err != nil {
		log.Fatalf("redis error: %s", err)
	}
	defer redis.Close()

	mux := http.NewServeMux()
	mux.HandleFunc("POST /shorten", handlePostShort(cassandra, redis, baseURL))
	mux.HandleFunc("GET /shorten/{code}", handleGetShort(cassandra, redis))

	slog.Info("server running", "addr", ":8080")
	if err := http.ListenAndServe(":8080", mux); err != nil {
		log.Fatalf("server error: %s", err)
	}
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(v)
}

func handlePostShort(cassandra *database.Cassandra, redis *database.Redis, baseURL string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var body struct {
			URL string `json:"url"`
		}
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid body"})
			return
		}

		parsed, err := url.ParseRequestURI(body.URL)
		if err != nil || (parsed.Scheme != "http" && parsed.Scheme != "https") {
			writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid URL: must be http or https"})
			return
		}

		h, err := shortener.NewHashID()
		if err != nil {
			slog.Error("failed to create hashid", "err", err)
			writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "internal error"})
			return
		}

		nextID, err := redis.Client.Incr(r.Context(), "url_counter").Result()
		if err != nil {
			slog.Error("failed to generate ID", "err", err)
			writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "failed to generate ID"})
			return
		}

		code, err := shortener.Encode(h, int(nextID))
		if err != nil {
			slog.Error("failed to encode ID", "err", err)
			writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "internal error"})
			return
		}

		if err := cassandra.Session.Query(
			`INSERT INTO urls (short_code, original_url, created_at) VALUES (?, ?, ?)`,
			code, body.URL, time.Now(),
		).Exec(); err != nil {
			slog.Error("failed to insert URL", "err", err)
			writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "failed to save URL"})
			return
		}

		writeJSON(w, http.StatusCreated, map[string]string{"short_url": baseURL + "/shorten/" + code})
	}
}

func handleGetShort(cassandra *database.Cassandra, redis *database.Redis) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		code := r.PathValue("code")

		ip := r.Header.Get("X-Forwarded-For")
		if ip == "" {
			ip, _, _ = net.SplitHostPort(r.RemoteAddr)
		}

		go func() {
			ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
			defer cancel()
			if err := cassandra.Session.Query(
				`INSERT INTO clicks (short_code, clicked_at, ip_address, user_agent, referer, language)
				 VALUES (?, ?, ?, ?, ?, ?)`,
				code, time.Now(), ip, r.UserAgent(), r.Referer(), r.Header.Get("Accept-Language"),
			).WithContext(ctx).Exec(); err != nil {
				slog.Error("failed to record click", "err", err, "code", code)
			}
		}()

		cachedURL, err := redis.Client.Get(r.Context(), code).Result()
		if err == nil {
			http.Redirect(w, r, cachedURL, http.StatusFound)
			return
		}

		var originalURL string
		if err := cassandra.Session.Query(
			`SELECT original_url FROM urls WHERE short_code = ?`, code,
		).Scan(&originalURL); err != nil {
			http.Error(w, "URL not found", http.StatusNotFound)
			return
		}

		redis.Client.Set(r.Context(), code, originalURL, 24*time.Hour)
		http.Redirect(w, r, originalURL, http.StatusFound)
	}
}
