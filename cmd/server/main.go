package main

import (
	"flag"
	"log"
	"net/http"
	"sync"

	"github.com/gorilla/websocket"
)

var (
	listen = flag.String("listen", ":8080", "listen address")
	dir    = flag.String("dir", ".", "directory to serve")
)

var upgrader = websocket.Upgrader{
	CheckOrigin: func(*http.Request) bool { return true },
}

// StartMessage signals that both Online roles are connected.
const StartMessage = byte(0xff)

// onlineSession stores the two roles in the active Online session.
type onlineSession struct {
	mu    sync.Mutex
	roles map[string]*websocket.Conn
}

var session onlineSession

// init prepares the role map used by the Online WebSocket session.
func init() {
	session.roles = make(map[string]*websocket.Conn)
}

// websocketHandler upgrades host and guest connections, starts the session
// once both roles are present, and relays binary messages between them.
func (s *onlineSession) websocketHandler(w http.ResponseWriter, r *http.Request) {
	role := r.URL.Query().Get("role")
	if role != "host" && role != "guest" {
		http.Error(w, "role must be host or guest", http.StatusBadRequest)
		return
	}

	conn, err := upgrader.Upgrade(w, r, nil)
	if err != nil {
		return
	}

	s.mu.Lock()
	if s.roles[role] != nil {
		s.mu.Unlock()
		_ = conn.Close()
		return
	}
	s.roles[role] = conn
	host := s.roles["host"]
	guest := s.roles["guest"]
	if host != nil && guest != nil {
		_ = host.WriteMessage(websocket.BinaryMessage, []byte{StartMessage})
		_ = guest.WriteMessage(websocket.BinaryMessage, []byte{StartMessage})
	}
	s.mu.Unlock()

	for {
		messageType, payload, err := conn.ReadMessage()
		if err != nil {
			break
		}
		if messageType != websocket.BinaryMessage || len(payload) != 1 {
			continue
		}

		s.mu.Lock()
		peer := s.roles["guest"]
		if role == "guest" {
			peer = s.roles["host"]
		}
		if peer != nil {
			_ = peer.WriteMessage(websocket.BinaryMessage, payload)
		}
		s.mu.Unlock()
	}

	s.mu.Lock()
	delete(s.roles, role)
	s.mu.Unlock()
	_ = conn.Close()
}

func main() {
	flag.Parse()
	http.HandleFunc("/ws", session.websocketHandler)
	http.Handle("/", http.FileServer(http.Dir(*dir)))
	log.Printf("listening on %q...", *listen)
	err := http.ListenAndServe(*listen, nil)
	log.Fatalln(err)
}
