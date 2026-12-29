//go:build !js

package network

import (
	"fmt"
	"net/url"
	"os"
	"sync"

	"github.com/gorilla/websocket"
)

const (
	// StartMessage signals that both Online roles are connected and the session can start.
	StartMessage = byte(0xff)
)

// Conn is a WebSocket connection with binary message channels.
type Conn struct {
	socket   *websocket.Conn
	messages chan []byte
	errors   chan error
	close    sync.Once
}

// Dial connects to the Online server as role and returns a single-byte WebSocket
// connection. ONLINE_HOST overrides the default 127.0.0.1:8080 server address.
func Dial(role string) (*Conn, error) {
	host := os.Getenv("ONLINE_HOST")
	if host == "" {
		host = "127.0.0.1:8080"
	}
	u := url.URL{Scheme: "ws", Host: host, Path: "/ws", RawQuery: "role=" + url.QueryEscape(role)}
	socket, _, err := websocket.DefaultDialer.Dial(u.String(), nil)
	if err != nil {
		return nil, fmt.Errorf("dial Online server: %w", err)
	}

	conn := &Conn{socket: socket, messages: make(chan []byte, 16), errors: make(chan error, 1)}
	go conn.read()
	return conn, nil
}

// read forwards binary WebSocket messages to the connection's message channel
// until the peer closes or an error occurs.
func (c *Conn) read() {
	for {
		messageType, payload, err := c.socket.ReadMessage()
		if err != nil {
			select {
			case c.errors <- err:
			default:
			}
			close(c.messages)
			return
		}
		if messageType == websocket.BinaryMessage && len(payload) == 1 {
			c.messages <- append([]byte(nil), payload...)
		}
	}
}

// Messages returns the channel of received one-byte binary messages.
func (c *Conn) Messages() <-chan []byte {
	return c.messages
}

// Errors returns connection errors and remote disconnections.
func (c *Conn) Errors() <-chan error {
	return c.errors
}

// Send sends message as one binary byte and returns a WebSocket write error.
func (c *Conn) Send(message byte) error {
	return c.socket.WriteMessage(websocket.BinaryMessage, []byte{message})
}

// Close closes the WebSocket connection and returns a close error.
func (c *Conn) Close() error {
	var err error
	c.close.Do(func() {
		err = c.socket.Close()
	})
	return err
}
