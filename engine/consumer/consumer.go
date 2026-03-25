package consumer

import (
	"context"
	"encoding/json"
	"fmt"
	"log"

	"github.com/segmentio/kafka-go"
	"github.com/sensor-fusion/shared/types"
)

const defaultTopic = "sensor.raw"

// Message mirrors kafka.Message so the Reader interface can be defined
// without importing kafka-go in calling packages.
type Message = kafka.Message

// Reader is the narrow interface over kafka.Reader that Consumer depends on.
// It allows the real Kafka reader to be swapped for a test double.
type Reader interface {
	ReadMessage(ctx context.Context) (kafka.Message, error)
	Close() error
}

// Consumer reads SensorEvents from a Kafka topic and dispatches them to a handler.
type Consumer struct {
	reader Reader
}

// NewConsumer creates a Consumer backed by a real kafka-go reader.
func NewConsumer(brokers []string, topic, groupID string) *Consumer {
	if topic == "" {
		topic = defaultTopic
	}
	r := kafka.NewReader(kafka.ReaderConfig{
		Brokers: brokers,
		Topic:   topic,
		GroupID: groupID,
	})
	return &Consumer{reader: r}
}

// NewConsumerWithReader creates a Consumer using the supplied Reader.
// This constructor is intended for tests.
func NewConsumerWithReader(r Reader) *Consumer {
	return &Consumer{reader: r}
}

// Run reads messages in a loop, unmarshals each into a SensorEvent, and calls
// handler. It returns when ctx is cancelled. Handler errors are logged and do
// not stop the loop. The underlying reader is always closed before Run returns.
func (c *Consumer) Run(ctx context.Context, handler func(types.SensorEvent) error) error {
	defer func() {
		if err := c.reader.Close(); err != nil {
			log.Printf("consumer: close reader: %v", err)
		}
	}()

	for {
		msg, err := c.reader.ReadMessage(ctx)
		if err != nil {
			if ctx.Err() != nil {
				return ctx.Err()
			}
			return fmt.Errorf("consumer: read message: %w", err)
		}

		var event types.SensorEvent
		if err := json.Unmarshal(msg.Value, &event); err != nil {
			log.Printf("consumer: unmarshal message key=%s: %v", string(msg.Key), err)
			continue
		}

		if err := handler(event); err != nil {
			log.Printf("consumer: handler error event=%s: %v", event.ID, err)
		}
	}
}
