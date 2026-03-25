package main

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"

	kafka "github.com/segmentio/kafka-go"
	"github.com/sensor-fusion/api/db"
	"github.com/sensor-fusion/api/handlers"
	"github.com/sensor-fusion/api/ws"
	"github.com/sensor-fusion/shared/types"
)

func getEnv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}

// proxyToSimulator returns a handler that proxies the request to the simulator
// control API at simulatorURL. The action determines the path suffix and HTTP
// method used for POST actions vs GET queries.
func proxyToSimulator(simulatorURL string) func(action string, method string) http.HandlerFunc {
	httpClient := &http.Client{Timeout: 5 * time.Second}
	return func(action string, method string) http.HandlerFunc {
		return func(w http.ResponseWriter, r *http.Request) {
			target := fmt.Sprintf("%s/api/scenario/%s", simulatorURL, action)
			if action == "list" {
				target = fmt.Sprintf("%s/api/scenarios", simulatorURL)
			}

			req, err := http.NewRequestWithContext(r.Context(), method, target, nil)
			if err != nil {
				http.Error(w, "failed to build upstream request", http.StatusInternalServerError)
				return
			}

			resp, err := httpClient.Do(req)
			if err != nil {
				http.Error(w, fmt.Sprintf("simulator unavailable: %v", err), http.StatusBadGateway)
				return
			}
			defer resp.Body.Close()

			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(resp.StatusCode)
			if _, err := io.Copy(w, resp.Body); err != nil {
				log.Printf("api: proxy copy: %v", err)
			}
		}
	}
}

func main() {
	brokers := getEnv("KAFKA_BROKERS", "localhost:9092")
	dbURL := getEnv("DB_URL", "postgres://sensor:sensor_pass@localhost:5432/sensor_fusion?sslmode=disable")
	addr := getEnv("API_ADDR", ":8080")
	simulatorURL := getEnv("SIMULATOR_URL", "http://localhost:8081")

	log.Printf("api: starting — addr=%s brokers=%s", addr, brokers)

	// --- DB ---
	queries, err := db.New(dbURL)
	if err != nil {
		log.Fatalf("api: init db: %v", err)
	}
	defer queries.Close()

	// --- WebSocket hub ---
	hub := ws.NewHub()
	go hub.Run()

	// --- HTTP routes ---
	mux := http.NewServeMux()
	mux.HandleFunc("GET /api/health", handlers.Health())
	mux.HandleFunc("GET /api/tracks", handlers.GetTracks(queries))
	mux.HandleFunc("GET /api/tracks/{id}/history", handlers.GetTrackHistory(queries))
	mux.HandleFunc("GET /api/alerts", handlers.GetAlerts(queries))
	mux.HandleFunc("GET /api/sensors/status", handlers.GetSensorStatus(queries))
	mux.HandleFunc("GET /api/events/timeline", handlers.GetTimeline(queries))
	mux.HandleFunc("/ws", hub.HandleWS)

	// Scenario control — proxied to simulator control API.
	proxy := proxyToSimulator(simulatorURL)
	mux.HandleFunc("POST /api/scenario/start", proxy("start", http.MethodPost))
	mux.HandleFunc("POST /api/scenario/stop", proxy("stop", http.MethodPost))
	mux.HandleFunc("POST /api/scenario/restart", proxy("restart", http.MethodPost))
	mux.HandleFunc("GET /api/scenario/status", proxy("status", http.MethodGet))
	mux.HandleFunc("GET /api/scenarios", proxy("list", http.MethodGet))

	// CORS middleware wrapping the mux.
	corsHandler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type")
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, OPTIONS")
		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusNoContent)
			return
		}
		mux.ServeHTTP(w, r)
	})

	// --- Kafka subscriber for sensor.fused → WS broadcast ---
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	go func() {
		reader := kafka.NewReader(kafka.ReaderConfig{
			Brokers:  strings.Split(brokers, ","),
			Topic:    "sensor.fused",
			GroupID:  "api-group",
			MaxBytes: 10e6,
		})
		defer func() {
			if err := reader.Close(); err != nil {
				log.Printf("api: kafka reader close: %v", err)
			}
		}()

		log.Printf("api: subscribing to sensor.fused")
		for {
			msg, err := reader.ReadMessage(ctx)
			if err != nil {
				if ctx.Err() != nil {
					return // shutting down
				}
				log.Printf("api: kafka read: %v", err)
				time.Sleep(time.Second)
				continue
			}
			var env types.WSEnvelope
			if err := json.Unmarshal(msg.Value, &env); err != nil {
				log.Printf("api: unmarshal envelope: %v", err)
				continue
			}
			if err := hub.Broadcast(env); err != nil {
				log.Printf("api: broadcast: %v", err)
			}
		}
	}()

	// --- HTTP server with graceful shutdown ---
	srv := &http.Server{
		Addr:         addr,
		Handler:      corsHandler,
		ReadTimeout:  15 * time.Second,
		WriteTimeout: 15 * time.Second,
		IdleTimeout:  60 * time.Second,
	}

	go func() {
		log.Printf("api: listening on %s", addr)
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("api: listen: %v", err)
		}
	}()

	<-ctx.Done()
	log.Printf("api: shutting down")

	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := srv.Shutdown(shutdownCtx); err != nil {
		log.Printf("api: shutdown: %v", err)
	}
	log.Printf("api: shutdown complete")
}
