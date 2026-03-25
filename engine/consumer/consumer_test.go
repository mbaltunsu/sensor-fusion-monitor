package consumer_test

import (
	"context"
	"encoding/json"
	"errors"
	"testing"
	"time"

	"github.com/segmentio/kafka-go"
	"github.com/sensor-fusion/engine/consumer"
	"github.com/sensor-fusion/shared/types"
)

// mockReader is a test double that replays pre-built messages then blocks.
type mockReader struct {
	messages []kafka.Message
	idx      int
	closed   bool
}

func (m *mockReader) ReadMessage(ctx context.Context) (kafka.Message, error) {
	if m.idx < len(m.messages) {
		msg := m.messages[m.idx]
		m.idx++
		return msg, nil
	}
	// Block until context is cancelled.
	<-ctx.Done()
	return kafka.Message{}, ctx.Err()
}

func (m *mockReader) Close() error {
	m.closed = true
	return nil
}

func makeMessage(t *testing.T, event types.SensorEvent) kafka.Message {
	t.Helper()
	b, err := json.Marshal(event)
	if err != nil {
		t.Fatalf("failed to marshal event: %v", err)
	}
	return kafka.Message{Key: []byte(event.ID), Value: b}
}

func TestConsumerDeliversEventToHandler(t *testing.T) {
	event := types.SensorEvent{
		ID:         "gps-001",
		Type:       types.GPS,
		Timestamp:  time.Now().UTC().Truncate(time.Millisecond),
		Lat:        34.0522,
		Lon:        -118.2437,
		Altitude:   500,
		Confidence: 0.95,
	}

	reader := &mockReader{messages: []kafka.Message{makeMessage(t, event)}}
	c := consumer.NewConsumerWithReader(reader)

	var received []types.SensorEvent
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()

	err := c.Run(ctx, func(e types.SensorEvent) error {
		received = append(received, e)
		cancel() // stop after first event
		return nil
	})

	// context.Canceled is expected after cancel() is called.
	if err != nil && !errors.Is(err, context.Canceled) && !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("Run returned unexpected error: %v", err)
	}

	if len(received) != 1 {
		t.Fatalf("expected 1 event delivered, got %d", len(received))
	}

	t.Run("event ID matches", func(t *testing.T) {
		if received[0].ID != event.ID {
			t.Errorf("ID mismatch: got %q, want %q", received[0].ID, event.ID)
		}
	})
	t.Run("event type matches", func(t *testing.T) {
		if received[0].Type != event.Type {
			t.Errorf("Type mismatch: got %q, want %q", received[0].Type, event.Type)
		}
	})
	t.Run("confidence matches", func(t *testing.T) {
		if received[0].Confidence != event.Confidence {
			t.Errorf("Confidence mismatch: got %f, want %f", received[0].Confidence, event.Confidence)
		}
	})
}

func TestConsumerDeliversManyEvents(t *testing.T) {
	events := []types.SensorEvent{
		{ID: "gps-001", Type: types.GPS, Confidence: 0.9},
		{ID: "radar-001", Type: types.Radar, Confidence: 0.85},
		{ID: "drone-001", Type: types.Drone, Confidence: 0.8},
	}

	msgs := make([]kafka.Message, len(events))
	for i, e := range events {
		msgs[i] = makeMessage(t, e)
	}

	reader := &mockReader{messages: msgs}
	c := consumer.NewConsumerWithReader(reader)

	var received []types.SensorEvent
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()

	err := c.Run(ctx, func(e types.SensorEvent) error {
		received = append(received, e)
		if len(received) == len(events) {
			cancel()
		}
		return nil
	})

	if err != nil && !errors.Is(err, context.Canceled) && !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("Run returned unexpected error: %v", err)
	}

	if len(received) != len(events) {
		t.Fatalf("expected %d events, got %d", len(events), len(received))
	}
	for i, want := range events {
		if received[i].ID != want.ID {
			t.Errorf("event[%d] ID: got %q, want %q", i, received[i].ID, want.ID)
		}
	}
}

func TestConsumerHandlerErrorContinues(t *testing.T) {
	// A handler error should not stop the consumer — log and continue.
	events := []types.SensorEvent{
		{ID: "bad-001", Type: types.GPS, Confidence: 0.9},
		{ID: "good-001", Type: types.GPS, Confidence: 0.9},
	}
	msgs := make([]kafka.Message, len(events))
	for i, e := range events {
		msgs[i] = makeMessage(t, e)
	}

	reader := &mockReader{messages: msgs}
	c := consumer.NewConsumerWithReader(reader)

	var received []string
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()

	err := c.Run(ctx, func(e types.SensorEvent) error {
		if e.ID == "bad-001" {
			return errors.New("handler error")
		}
		received = append(received, e.ID)
		cancel()
		return nil
	})

	if err != nil && !errors.Is(err, context.Canceled) && !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("Run returned unexpected error: %v", err)
	}
	if len(received) != 1 || received[0] != "good-001" {
		t.Errorf("expected good-001 to be processed after handler error, got %v", received)
	}
}

func TestConsumerReaderClosedOnStop(t *testing.T) {
	reader := &mockReader{messages: nil}
	c := consumer.NewConsumerWithReader(reader)

	ctx, cancel := context.WithTimeout(context.Background(), 50*time.Millisecond)
	defer cancel()

	_ = c.Run(ctx, func(e types.SensorEvent) error { return nil })

	if !reader.closed {
		t.Error("expected reader to be closed after Run exits")
	}
}
