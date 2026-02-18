package main

import (
	"encoding/json"
	"fmt"
	"net"
	"net/http"
	"shorter-link/database"
	"shorter-link/migrations"
	"shorter-link/shortener"
	"time"
)

func main() {
	if err := migrations.RunCassandraMigrations("localhost", 9042); err != nil {
		fmt.Printf("Migration error: %s\n", err)
		return
	}

	cassandra, err := database.NewCassandra("localhost", 9042, "shorter_link")
	if err != nil {
		fmt.Printf("Cassandra error: %s\n", err)
		return
	}

	defer cassandra.Close()

	redis, err := database.NewRedis("localhost:6379", "", 0)
	if err != nil {
		fmt.Printf("Redis error: %s\n", err)
		return
	}

	defer redis.Close()

	http.HandleFunc("POST /shorten", handlePostShort(cassandra, redis))
	http.HandleFunc("/shorten/{code}", handleGetShort(cassandra, redis))

	fmt.Println("Server is runnig on :8080")
	http.ListenAndServe(":8080", nil)
}

func handlePostShort(cassandra *database.Cassandra, redis *database.Redis) http.HandlerFunc {

	return func(w http.ResponseWriter, r *http.Request) {
		var body struct {
			URL string `json:url`
		}
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			http.Error(w, "Invalid body", http.StatusBadRequest)
			return
		}
		h, err := shortener.NewHashID()

		if err != nil {
			fmt.Printf("Hashid error: %s\n", err)
			return
		}

		nextID, err := redis.Client.Incr(r.Context(), "url_counter").Result()
		if err != nil {
			http.Error(w, "Failed to generate ID", http.StatusInternalServerError)
			return
		}

		code, err := shortener.Encode(h, int(nextID))

		cassandra.Session.Query(
			`INSERT INTO urls (short_code, original_url, created_at) VALUES (?, ?, ?)`,
			code, body.URL, time.Now(),
		).Exec()

		fmt.Fprintln(w, "URL shorted:", `http://localhost:8080/shorten/`+code)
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
			cassandra.Session.Query(
				`INSERT INTO clicks (short_code, clicked_at, ip_address, user_agent, referer, language) 
				 VALUES (?, ?, ?, ?, ?, ?)`,
				code, time.Now(), ip, r.UserAgent(), r.Referer(), r.Header.Get("Accept-Language"),
			).Exec()
		}()

		url, err := redis.Client.Get(r.Context(), code).Result()

		if err == nil {
			http.Redirect(w, r, url, http.StatusFound)
			return
		}

		var originalURL string
		err = cassandra.Session.Query(
			`SELECT original_url FROM urls WHERE short_code = ?`, code,
		).Scan(&originalURL)

		if err != nil {
			http.Error(w, "URL not found", http.StatusNotFound)
			return
		}

		redis.Client.Set(r.Context(), code, originalURL, 24*time.Hour)

		http.Redirect(w, r, originalURL, http.StatusFound)
	}
}
