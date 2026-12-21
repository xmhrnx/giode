// Package realtime provides a reconnecting WebSocket client. Run owns the
// connection until cancellation. Callbacks execute on its reader goroutine.
package realtime

import (
	"context"
	"errors"
	"sync"
	"time"

	"github.com/coder/websocket"
)

type Client struct {
	Trace     func(url, direction string, binary bool, size int)
	URL       string
	OnStatus  func(connected bool, err error)
	OnMessage func(data []byte, binary bool)
	Heartbeat time.Duration
	// Ping is an application-level heartbeat for browsers without control frames.
	Ping    []byte
	mu      sync.RWMutex
	conn    *websocket.Conn
	running bool
}

var ErrDisconnected = errors.New("realtime: disconnected")

func (c *Client) Send(ctx context.Context, b []byte, binary bool) error {
	c.mu.RLock()
	conn := c.conn
	c.mu.RUnlock()
	if conn == nil {
		return ErrDisconnected
	}
	kind := websocket.MessageText
	if binary {
		kind = websocket.MessageBinary
	}
	err := conn.Write(ctx, kind, b)
	if err == nil && c.Trace != nil {
		c.Trace(c.URL, "send", binary, len(b))
	}
	return err
}
func (c *Client) Run(ctx context.Context) error {
	c.mu.Lock()
	if c.running {
		c.mu.Unlock()
		return errors.New("realtime: already running")
	}
	c.running = true
	c.mu.Unlock()
	defer func() { c.mu.Lock(); c.running = false; c.mu.Unlock() }()
	delay := time.Second
	for ctx.Err() == nil {
		start := time.Now()
		err := c.session(ctx)
		if c.OnStatus != nil {
			c.OnStatus(false, err)
		}
		if time.Since(start) > time.Minute {
			delay = time.Second
		}
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(delay):
		}
		delay = min(delay*2, 30*time.Second)
	}
	return ctx.Err()
}
func (c *Client) session(parent context.Context) error {
	ctx, cancel := context.WithCancel(parent)
	defer cancel()
	conn, _, err := websocket.Dial(ctx, c.URL, nil)
	if err != nil {
		return err
	}
	c.mu.Lock()
	c.conn = conn
	c.mu.Unlock()
	defer func() { c.mu.Lock(); c.conn = nil; c.mu.Unlock(); conn.CloseNow() }()
	if c.OnStatus != nil {
		c.OnStatus(true, nil)
	}
	if c.Heartbeat > 0 {
		done := make(chan struct{})
		go func() {
			defer close(done)
			tick := time.NewTicker(c.Heartbeat)
			defer tick.Stop()
			for {
				select {
				case <-ctx.Done():
					return
				case <-tick.C:
					beat, stop := context.WithTimeout(ctx, c.Heartbeat)
					var err error
					if c.Ping != nil {
						err = conn.Write(beat, websocket.MessageText, c.Ping)
					} else {
						err = conn.Ping(beat)
					}
					stop()
					if err != nil {
						cancel()
						return
					}
				}
			}
		}()
		defer func() { cancel(); <-done }()
	}
	for {
		kind, b, err := conn.Read(ctx)
		if err != nil {
			return err
		}
		if c.Trace != nil {
			c.Trace(c.URL, "receive", kind == websocket.MessageBinary, len(b))
		}
		if c.OnMessage != nil {
			c.OnMessage(b, kind == websocket.MessageBinary)
		}
	}
}
