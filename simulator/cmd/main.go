package main

import (
	"context"
	"log"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"

	"github.com/sensor-fusion/shared/types"
	"github.com/sensor-fusion/simulator/kafka"
	"github.com/sensor-fusion/simulator/sensors"
)

func main() {
	brokers := getEnv("KAFKA_BROKERS", "localhost:9092")
	topic := getEnv("KAFKA_TOPIC", "sensor.raw")
	interval := getEnvDuration("SENSOR_INTERVAL", 1*time.Second)

	producer := kafka.NewProducer(strings.Split(brokers, ","), topic)
	defer producer.Close()

	ctx, cancel := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer cancel()

	ticker := time.NewTicker(interval)
	defer ticker.Stop()

	generators := []func() types.SensorEvent{
		sensors.GenerateGPS,
		sensors.GenerateRadar,
		sensors.GenerateDrone,
		sensors.GenerateNetwork,
		sensors.GenerateThermal,
	}

	log.Printf("simulator started: %d generators, interval=%v, brokers=%s, topic=%s",
		len(generators), interval, brokers, topic)

	for {
		select {
		case <-ctx.Done():
			log.Println("simulator shutting down")
			return
		case <-ticker.C:
			for _, gen := range generators {
				event := gen()
				if err := producer.Send(ctx, event); err != nil {
					log.Printf("send error: %v", err)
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
