package ws_test

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/gorilla/websocket"
	"github.com/sensor-fusion/api/ws"
	"github.com/sensor-fusion/shared/types"
)

// dialWS upgrades an httptest.Server URL to a WebSocket connection.
func dialWS(t *testing.T, srv *httptest.Server) *websocket.Conn {
	t.Helper()
	wsURL := "ws" + strings.TrimPrefix(srv.URL, "http") + "/ws"
	conn, _, err := websocket.DefaultDialer.Dial(wsURL, nil)
	if err != nil {
		t.Fatalf("ws dial: %v", err)
	}
	return conn
}

func TestHub_ClientConnectsAndReceivesBroadcast(t *testing.T) {
	hub := ws.NewHub()
	go hub.Run()

	srv := httptest.NewServer(http.HandlerFunc(hub.HandleWS))
	defer srv.Close()

	conn := dialWS(t, srv)
	defer conn.Close()

	// Give the hub time to register the client.
	time.Sleep(50 * time.Millisecond)

	payload, _ := json.Marshal(map[string]string{"key": "value"})
	env := types.WSEnvelope{
		Type:      "track_update",
		Timestamp: time.Now().UTC(),
		Payload:   json.RawMessage(payload),
	}

	if err := hub.Broadcast(env); err != nil {
		t.Fatalf("broadcast: %v", err)
	}

	conn.SetReadDeadline(time.Now().Add(2 * time.Second))
	_, msg, err := conn.ReadMessage()
	if err != nil {
		t.Fatalf("read message: %v", err)
	}

	var received types.WSEnvelope
	if err := json.Unmarshal(msg, &received); err != nil {
		t.Fatalf("unmarshal broadcast: %v", err)
	}
	if received.Type != "track_update" {
		t.Errorf("want type=track_update, got %q", received.Type)
	}
}

func TestHub_ClientDisconnectNoPanic(t *testing.T) {
	hub := ws.NewHub()
	go hub.Run()

	srv := httptest.NewServer(http.HandlerFunc(hub.HandleWS))
	defer srv.Close()

	conn := dialWS(t, srv)

	// Close client side cleanly.
	conn.WriteMessage(websocket.CloseMessage, websocket.FormatCloseMessage(websocket.CloseNormalClosure, ""))
	conn.Close()

	// Wait for hub to process unregister.
	time.Sleep(100 * time.Millisecond)

	// Broadcasting after disconnect must not panic.
	payload, _ := json.Marshal("noop")
	env := types.WSEnvelope{
		Type:      "ping",
		Timestamp: time.Now().UTC(),
		Payload:   json.RawMessage(payload),
	}
	if err := hub.Broadcast(env); err != nil {
		t.Fatalf("unexpected broadcast error after disconnect: %v", err)
	}
}

func TestHub_MultipleClientsReceiveBroadcast(t *testing.T) {
	hub := ws.NewHub()
	go hub.Run()

	srv := httptest.NewServer(http.HandlerFunc(hub.HandleWS))
	defer srv.Close()

	c1 := dialWS(t, srv)
	defer c1.Close()
	c2 := dialWS(t, srv)
	defer c2.Close()

	time.Sleep(50 * time.Millisecond)

	payload, _ := json.Marshal("hello")
	env := types.WSEnvelope{
		Type:      "alert",
		Timestamp: time.Now().UTC(),
		Payload:   json.RawMessage(payload),
	}
	if err := hub.Broadcast(env); err != nil {
		t.Fatalf("broadcast: %v", err)
	}

	for i, conn := range []*websocket.Conn{c1, c2} {
		conn.SetReadDeadline(time.Now().Add(2 * time.Second))
		_, msg, err := conn.ReadMessage()
		if err != nil {
			t.Fatalf("client %d read: %v", i+1, err)
		}
		var received types.WSEnvelope
		if err := json.Unmarshal(msg, &received); err != nil {
			t.Fatalf("client %d unmarshal: %v", i+1, err)
		}
		if received.Type != "alert" {
			t.Errorf("client %d: want type=alert, got %q", i+1, received.Type)
		}
	}
}
