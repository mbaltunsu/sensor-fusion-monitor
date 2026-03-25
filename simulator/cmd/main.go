package main

import (
	"context"
	"encoding/json"
	"log"
	"net/http"
	"os"
	"os/signal"
	"strings"
	"sync"
	"syscall"
	"time"

	"github.com/sensor-fusion/simulator/kafka"
	"github.com/sensor-fusion/simulator/scenarios"
)

// simulatorState holds mutable runtime state protected by a mutex.
type simulatorState struct {
	mu        sync.Mutex
	running   bool
	mgr       *scenarios.ScenarioManager
	scenario  *scenarios.Scenario
	tickCount int
}

func (s *simulatorState) start() {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.running {
		return
	}
	s.running = true
}

func (s *simulatorState) stop() {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.running = false
}

func (s *simulatorState) restart() {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.mgr.Reset()
	s.tickCount = 0
	s.running = true
}

func (s *simulatorState) isRunning() bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.running
}

func (s *simulatorState) incrementTick() {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.tickCount++
}

func (s *simulatorState) status() map[string]interface{} {
	s.mu.Lock()
	defer s.mu.Unlock()
	objects := make([]map[string]interface{}, 0, len(s.scenario.Objects))
	for _, obj := range s.scenario.Objects {
		objects = append(objects, map[string]interface{}{
			"id":      obj.ID,
			"label":   obj.Label,
			"type":    obj.ObjType,
			"active":  obj.Active,
			"lat":     obj.CurrentLat,
			"lon":     obj.CurrentLon,
			"alt":     obj.CurrentAlt,
			"heading": obj.Heading,
		})
	}
	return map[string]interface{}{
		"scenario":   s.scenario.Name,
		"running":    s.running,
		"tick_count": s.tickCount,
		"objects":    objects,
	}
}

func main() {
	brokers := getEnv("KAFKA_BROKERS", "localhost:9092")
	topic := getEnv("KAFKA_TOPIC", "sensor.raw")
	interval := getEnvDuration("SENSOR_INTERVAL", 1*time.Second)
	controlAddr := getEnv("SIMULATOR_CONTROL_ADDR", ":8081")

	producer := kafka.NewProducer(strings.Split(brokers, ","), topic)
	defer producer.Close()

	sc := scenarios.DemoScenario()
	state := &simulatorState{
		running:  false, // paused until user starts via API
		mgr:      scenarios.NewManager(sc),
		scenario: sc,
	}

	log.Printf("simulator: scenario=demo objects=%d interval=%v brokers=%s topic=%s",
		len(sc.Objects), interval, brokers, topic)
	log.Printf("simulator: starting PAUSED — POST /api/scenario/start to begin")

	// --- Control HTTP server on :8081 ---
	controlMux := http.NewServeMux()

	addCORS := func(next http.HandlerFunc) http.HandlerFunc {
		return func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Access-Control-Allow-Origin", "*")
			w.Header().Set("Access-Control-Allow-Headers", "Content-Type")
			w.Header().Set("Access-Control-Allow-Methods", "GET, POST, OPTIONS")
			if r.Method == http.MethodOptions {
				w.WriteHeader(http.StatusNoContent)
				return
			}
			next(w, r)
		}
	}

	writeJSON := func(w http.ResponseWriter, v interface{}) {
		w.Header().Set("Content-Type", "application/json")
		if err := json.NewEncoder(w).Encode(v); err != nil {
			log.Printf("simulator: write json: %v", err)
		}
	}

	controlMux.HandleFunc("/api/scenario/start", addCORS(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
			return
		}
		state.start()
		log.Printf("simulator: scenario started")
		writeJSON(w, map[string]string{"status": "started"})
	}))

	controlMux.HandleFunc("/api/scenario/stop", addCORS(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
			return
		}
		state.stop()
		log.Printf("simulator: scenario stopped")
		writeJSON(w, map[string]string{"status": "stopped"})
	}))

	controlMux.HandleFunc("/api/scenario/restart", addCORS(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
			return
		}
		state.restart()
		log.Printf("simulator: scenario restarted")
		writeJSON(w, map[string]string{"status": "restarted"})
	}))

	controlMux.HandleFunc("/api/scenario/status", addCORS(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
			return
		}
		writeJSON(w, state.status())
	}))

	controlMux.HandleFunc("/api/scenarios", addCORS(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
			return
		}
		writeJSON(w, map[string]interface{}{
			"scenarios": []map[string]string{
				{"name": "demo", "description": "Aircraft patrol, convoy, and hostile UAV incursion over LA basin"},
			},
		})
	}))

	go func() {
		log.Printf("simulator: control API on %s", controlAddr)
		if err := http.ListenAndServe(controlAddr, controlMux); err != nil && err != http.ErrServerClosed {
			log.Fatalf("simulator: control server: %v", err)
		}
	}()

	// --- Main event loop ---
	ctx, cancel := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer cancel()

	ticker := time.NewTicker(interval)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			log.Println("simulator: shutting down")
			return
		case <-ticker.C:
			if !state.isRunning() {
				continue
			}

			state.mu.Lock()
			events := state.mgr.Tick(time.Now())
			state.tickCount++
			state.mu.Unlock()

			for _, event := range events {
				if err := producer.Send(ctx, event); err != nil {
					log.Printf("simulator: send error: %v", err)
				}
			}
		}
	}
}

func getEnv(key, defaultVal string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return defaultVal
}

func getEnvDuration(key string, defaultVal time.Duration) time.Duration {
	v := os.Getenv(key)
	if v == "" {
		return defaultVal
	}
	d, err := time.ParseDuration(v)
	if err != nil {
		log.Printf("invalid %s %q, using default %v: %v", key, v, defaultVal, err)
		return defaultVal
	}
	return d
}
