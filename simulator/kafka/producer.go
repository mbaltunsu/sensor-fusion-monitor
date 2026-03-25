package kafka

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/segmentio/kafka-go"
	"github.com/sensor-fusion/shared/types"
)

const defaultTopic = "sensor.raw"

// Message mirrors kafka.Message so the Writer interface can be defined without
// importing kafka-go in the test package.
type Message = kafka.Message

// Writer is the narrow interface over kafka.Writer that Producer depends on.
// It allows the real Kafka writer to be swapped for a test spy.
type Writer interface {
	WriteMessages(ctx context.Context, msgs ...Message) error
	Close() error
}

// Producer serialises SensorEvents to JSON and writes them to a Kafka topic.
type Producer struct {
	writer Writer
}

// NewProducer creates a Producer backed by a real kafka-go writer.
func NewProducer(brokers []string, topic string) *Producer {
	if topic == "" {
		topic = defaultTopic
	}
	w := kafka.NewWriter(kafka.WriterConfig{
		Brokers:  brokers,
		Topic:    topic,
		Balancer: &kafka.LeastBytes{},
	})
	return &Producer{writer: w}
}

// NewProducerWithWriter creates a Producer using the supplied Writer.
// This constructor is used in tests to inject a mock.
func NewProducerWithWriter(w Writer) *Producer {
	return &Producer{writer: w}
}

// Send marshals event to JSON and publishes it to Kafka.
// The event ID is used as the Kafka message key for partition affinity.
func (p *Producer) Send(ctx context.Context, event types.SensorEvent) error {
	payload, err := json.Marshal(event)
	if err != nil {
		return fmt.Errorf("kafka producer: marshal event %s: %w", event.ID, err)
	}
	msg := Message{
		Key:   []byte(event.ID),
		Value: payload,
	}
	if err := p.writer.WriteMessages(ctx, msg); err != nil {
		return fmt.Errorf("kafka producer: write message %s: %w", event.ID, err)
	}
	return nil
}

// Close flushes pending messages and closes the underlying writer.
func (p *Producer) Close() error {
	return p.writer.Close()
}
