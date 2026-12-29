package main

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/gorilla/websocket"
)

// TestOnlineSessionRelaysBinaryMessages verifies that the server starts a session
// and forwards one-byte moves from host to guest.
func TestOnlineSessionRelaysBinaryMessages(t *testing.T) {
	session = onlineSession{roles: make(map[string]*websocket.Conn)}
	server := httptest.NewServer(http.HandlerFunc(session.websocketHandler))
	defer server.Close()

	wsURL := "ws" + strings.TrimPrefix(server.URL, "http") + "/ws"
	host, _, err := websocket.DefaultDialer.Dial(wsURL+"?role=host", nil)
	if err != nil {
		t.Fatalf("dial host: %v", err)
	}
	defer func() {
		if err := host.Close(); err != nil {
			t.Errorf("close host connection: %v", err)
		}
	}()
	guest, _, err := websocket.DefaultDialer.Dial(wsURL+"?role=guest", nil)
	if err != nil {
		t.Fatalf("dial guest: %v", err)
	}
	defer func() {
		if err := guest.Close(); err != nil {
			t.Errorf("close guest connection: %v", err)
		}
	}()

	for _, conn := range []*websocket.Conn{host, guest} {
		if err := conn.SetReadDeadline(time.Now().Add(2 * time.Second)); err != nil {
			t.Fatalf("set read deadline: %v", err)
		}
		messageType, payload, err := conn.ReadMessage()
		if err != nil {
			t.Fatalf("read start message: %v", err)
		}
		if messageType != websocket.BinaryMessage || len(payload) != 1 || payload[0] != StartMessage {
			t.Fatalf("start message = (%d, %v), want binary StartMessage", messageType, payload)
		}
	}

	move := byte(0xe0)
	if err := host.WriteMessage(websocket.BinaryMessage, []byte{move}); err != nil {
		t.Fatalf("write move: %v", err)
	}
	if err := guest.SetReadDeadline(time.Now().Add(2 * time.Second)); err != nil {
		t.Fatalf("set guest read deadline: %v", err)
	}
	messageType, payload, err := guest.ReadMessage()
	if err != nil {
		t.Fatalf("read relayed move: %v", err)
	}
	if messageType != websocket.BinaryMessage || len(payload) != 1 || payload[0] != move {
		t.Fatalf("relayed move = (%d, %v), want (%d, [%08b])", messageType, payload, websocket.BinaryMessage, move)
	}
}
