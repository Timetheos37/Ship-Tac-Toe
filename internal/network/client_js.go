//go:build js

package network

import (
	"fmt"
	"net/url"
	"sync"
	"syscall/js"
)

const (
	// StartMessage signals that both LAN roles are connected and the session can start.
	StartMessage = byte(0xff)
)

// Conn is a browser WebSocket connection with binary message channels.
type Conn struct {
	socket   js.Value
	messages chan []byte
	close    sync.Once
}

// Dial connects to the LAN server as role using the page's current host and
// returns a browser WebSocket connection.
func Dial(role string) (*Conn, error) {
	location := js.Global().Get("location")
	scheme := "ws"
	if location.Get("protocol").String() == "https:" {
		scheme = "wss"
	}
	u := url.URL{
		Scheme:   scheme,
		Host:     location.Get("host").String(),
		Path:     "/ws",
		RawQuery: "role=" + url.QueryEscape(role),
	}
	socket := js.Global().Get("WebSocket").New(u.String())
	socket.Set("binaryType", "arraybuffer")

	conn := &Conn{socket: socket, messages: make(chan []byte, 16)}
	socket.Set("onmessage", js.FuncOf(func(this js.Value, args []js.Value) interface{} {
		data := args[0].Get("data")
		if data.Type() == js.TypeObject {
			array := js.Global().Get("Uint8Array").New(data)
			if array.Get("length").Int() == 1 {
				conn.messages <- []byte{byte(array.Index(0).Int())}
			}
		}
		return nil
	}))
	socket.Set("onclose", js.FuncOf(func(this js.Value, args []js.Value) interface{} {
		close(conn.messages)
		return nil
	}))
	if socket.IsUndefined() {
		return nil, fmt.Errorf("browser WebSocket is unavailable")
	}
	return conn, nil
}

// Messages returns the channel of received one-byte binary messages.
func (c *Conn) Messages() <-chan []byte {
	return c.messages
}

// Send sends message as one binary byte and returns a WebSocket send error.
func (c *Conn) Send(message byte) error {
	array := js.Global().Get("Uint8Array").New(1)
	array.SetIndex(0, message)
	c.socket.Call("send", array)
	return nil
}

// Close closes the browser WebSocket connection.
func (c *Conn) Close() error {
	c.close.Do(func() {
		c.socket.Call("close")
	})
	return nil
}
