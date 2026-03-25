package main

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"

	"github.com/segmentio/kafka-go"
	"github.com/sensor-fusion/engine/anomaly"
	"github.com/sensor-fusion/engine/consumer"
	"github.com/sensor-fusion/engine/fusion"
	"github.com/sensor-fusion/engine/store"
	"github.com/sensor-fusion/shared/types"
)

func getEnv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}

func main() {
	brokers := strings.Split(getEnv("KAFKA_BROKERS", "localhost:9092"), ",")
	dbURL := getEnv("DB_URL", "postgres://sensor:sensor_pass@localhost:5432/sensor_fusion?sslmode=disable")

	log.Printf("engine: starting — brokers=%v db=%s", brokers, dbURL)

	// --- Store ---
	st, err := store.New(dbURL)
	if err != nil {
		log.Fatalf("engine: init store: %v", err)
	}
	defer st.Close()

	// --- Kafka producer for sensor.fused ---
	writer := &kafka.Writer{
		Addr:                   kafka.TCP(brokers...),
		Topic:                  "sensor.fused",
		Balancer:               &kafka.LeastBytes{},
		AllowAutoTopicCreation: true,
	}
	defer func() {
		if err := writer.Close(); err != nil {
			log.Printf("engine: close kafka writer: %v", err)
		}
	}()

	// --- Core components ---
	tracker := fusion.NewTracker()
	detector := anomaly.NewDetector()

	// --- Kafka consumer for sensor.raw ---
	cons := consumer.NewConsumer(brokers, "sensor.raw", "engine-group")

	// --- Context with graceful shutdown ---
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	handler := func(event types.SensorEvent) error {
		hCtx, cancel := context.WithTimeout(ctx, 5*time.Second)
		defer cancel()

		// (a) Persist raw event.
		if err := st.InsertSensorEvent(hCtx, event); err != nil {
			log.Printf("engine: insert sensor event %s: %v", event.ID, err)
		}

		// (b) Anomaly check on raw event.
		if alert := detector.Check(event); alert != nil {
			if err := st.InsertAlert(hCtx, *alert); err != nil {
				log.Printf("engine: insert anomaly alert %s: %v", alert.ID, err)
			}
			if err := publishEnvelope(hCtx, writer, "alert", alert.ID, alert); err != nil {
				log.Printf("engine: publish anomaly alert %s: %v", alert.ID, err)
			}
			// Do not drop — still process through tracker.
		}

		// (c) Fuse through tracker.
		track, alerts := tracker.ProcessEvent(event)

		// (d) Anomaly check on fused track.
		if trackAlert := detector.CheckTrack(*track); trackAlert != nil {
			alerts = append(alerts, trackAlert)
		}

		// (e) Persist fused track.
		if err := st.InsertTrack(hCtx, *track); err != nil {
			log.Printf("engine: insert track %s: %v", track.ID, err)
		}

		// (f) Publish track update to sensor.fused.
		if err := publishEnvelope(hCtx, writer, "track_update", track.ID, track); err != nil {
			log.Printf("engine: publish track %s: %v", track.ID, err)
		}

		// (e+f) Persist and publish each alert.
		for _, a := range alerts {
			if err := st.InsertAlert(hCtx, *a); err != nil {
				log.Printf("engine: insert alert %s: %v", a.ID, err)
			}
			if err := publishEnvelope(hCtx, writer, "alert", a.ID, a); err != nil {
				log.Printf("engine: publish alert %s: %v", a.ID, err)
			}
		}

		return nil
	}

	log.Printf("engine: listening on sensor.raw")
	if err := cons.Run(ctx, handler); err != nil && ctx.Err() == nil {
		log.Fatalf("engine: consumer exited with error: %v", err)
	}
	log.Printf("engine: shutdown complete")
}

// publishEnvelope marshals payload into a WSEnvelope and writes it to Kafka.
func publishEnvelope(ctx context.Context, w *kafka.Writer, msgType, key string, payload any) error {
	payloadBytes, err := json.Marshal(payload)
	if err != nil {
		return fmt.Errorf("marshal payload: %w", err)
	}
	env := types.WSEnvelope{
		Type:      msgType,
		Timestamp: time.Now().UTC(),
		Payload:   json.RawMessage(payloadBytes),
	}
	envBytes, err := json.Marshal(env)
	if err != nil {
		return fmt.Errorf("marshal envelope: %w", err)
	}
	return w.WriteMessages(ctx, kafka.Message{
		Key:   []byte(key),
		Value: envBytes,
	})
}
