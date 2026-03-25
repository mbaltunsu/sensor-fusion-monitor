package kafka_test

import (
	"context"
	"encoding/json"
	"testing"
	"time"

	"github.com/sensor-fusion/shared/types"
	sfkafka "github.com/sensor-fusion/simulator/kafka"
)

// mockWriter is a spy that captures messages sent through the Sender interface.
type mockWriter struct {
	written [][]byte
	keys    [][]byte
}

func (m *mockWriter) WriteMessages(ctx context.Context, msgs ...sfkafka.Message) error {
	for _, msg := range msgs {
		m.written = append(m.written, msg.Value)
		m.keys = append(m.keys, msg.Key)
	}
	return nil
}

func (m *mockWriter) Close() error { return nil }

func TestProducerSend(t *testing.T) {
	spy := &mockWriter{}
	p := sfkafka.NewProducerWithWriter(spy)

	event := types.SensorEvent{
		ID:         "gps-abc123",
		Type:       types.GPS,
		Timestamp:  time.Now(),
		Lat:        34.0522,
		Lon:        -118.2437,
		Altitude:   500,
		Confidence: 0.95,
	}

	err := p.Send(context.Background(), event)
	if err != nil {
		t.Fatalf("Send returned unexpected error: %v", err)
	}

	t.Run("exactly one message written", func(t *testing.T) {
		if len(spy.written) != 1 {
			t.Fatalf("expected 1 message written, got %d", len(spy.written))
		}
	})

	t.Run("message deserializes to original event", func(t *testing.T) {
		var decoded types.SensorEvent
		if err := json.Unmarshal(spy.written[0], &decoded); err != nil {
			t.Fatalf("failed to unmarshal written bytes: %v", err)
		}
		if decoded.ID != event.ID {
			t.Errorf("ID mismatch: got %q, want %q", decoded.ID, event.ID)
		}
		if decoded.Type != event.Type {
			t.Errorf("Type mismatch: got %q, want %q", decoded.Type, event.Type)
		}
		if decoded.Confidence != event.Confidence {
			t.Errorf("Confidence mismatch: got %f, want %f", decoded.Confidence, event.Confidence)
		}
	})

	t.Run("message key is event ID", func(t *testing.T) {
		if string(spy.keys[0]) != event.ID {
			t.Errorf("key mismatch: got %q, want %q", string(spy.keys[0]), event.ID)
		}
	})
}

func TestProducerClose(t *testing.T) {
	spy := &mockWriter{}
	p := sfkafka.NewProducerWithWriter(spy)
	if err := p.Close(); err != nil {
		t.Errorf("Close returned unexpected error: %v", err)
	}
}
