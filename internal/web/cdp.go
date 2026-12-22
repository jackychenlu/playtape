package web

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"sync"

	"github.com/coder/websocket"
)

// conn is a small Chrome DevTools Protocol client: numbered calls out,
// numbered answers and events back.
type conn struct {
	ws      *websocket.Conn
	onEvent func(method string, params json.RawMessage)
	closed  chan struct{}
	cancel  context.CancelFunc

	mu      sync.Mutex
	next    int
	waiting map[int]chan message
	events  map[string]chan struct{}
}

type message struct {
	ID        int             `json:"id,omitempty"`
	SessionID string          `json:"sessionId,omitempty"`
	Method    string          `json:"method,omitempty"`
	Params    json.RawMessage `json:"params,omitempty"`
	Result    json.RawMessage `json:"result,omitempty"`
	Error     *struct {
		Message string `json:"message"`
	} `json:"error,omitempty"`
}

func dial(ctx context.Context, endpoint string) (*conn, error) {
	ws, _, err := websocket.Dial(ctx, endpoint, nil)
	if err != nil {
		return nil, err
	}
	ws.SetReadLimit(-1) // screenshots are large
	life, cancel := context.WithCancel(context.Background())
	c := &conn{ws: ws, closed: make(chan struct{}), cancel: cancel,
		waiting: map[int]chan message{}, events: map[string]chan struct{}{}}
	go c.read(life)
	return c, nil
}

func (c *conn) read(ctx context.Context) {
	defer close(c.closed)
	for {
		_, raw, err := c.ws.Read(ctx)
		if err != nil {
			return
		}
		var msg message
		if json.Unmarshal(raw, &msg) != nil {
			continue
		}
		c.mu.Lock()
		if msg.ID != 0 {
			if ch := c.waiting[msg.ID]; ch != nil {
				delete(c.waiting, msg.ID)
				ch <- msg
			}
			c.mu.Unlock()
			continue
		}
		key := msg.SessionID + " " + msg.Method
		if ch := c.events[key]; ch != nil {
			delete(c.events, key)
			close(ch)
		}
		on := c.onEvent
		c.mu.Unlock()
		if on != nil {
			on(msg.Method, msg.Params)
		}
	}
}

// expect returns a channel that closes when the event next arrives.
func (c *conn) expect(session, method string) <-chan struct{} {
	ch := make(chan struct{})
	c.mu.Lock()
	c.events[session+" "+method] = ch
	c.mu.Unlock()
	return ch
}

func (c *conn) call(ctx context.Context, session, method string, params, out any) error {
	ch := make(chan message, 1)
	c.mu.Lock()
	c.next++
	id := c.next
	c.waiting[id] = ch
	c.mu.Unlock()
	req := message{ID: id, SessionID: session, Method: method}
	if params != nil {
		raw, err := json.Marshal(params)
		if err != nil {
			return err
		}
		if string(raw) != "null" {
			req.Params = raw
		}
	}
	raw, err := json.Marshal(req)
	if err != nil {
		return err
	}
	if err := c.ws.Write(ctx, websocket.MessageText, raw); err != nil {
		return fmt.Errorf("%s: %w", method, err)
	}
	select {
	case msg := <-ch:
		if msg.Error != nil {
			return fmt.Errorf("%s: %s", method, msg.Error.Message)
		}
		if out != nil {
			return json.Unmarshal(msg.Result, out)
		}
		return nil
	case <-c.closed:
		return errors.New("Chrome closed")
	case <-ctx.Done():
		c.mu.Lock()
		delete(c.waiting, id)
		c.mu.Unlock()
		return fmt.Errorf("%s: %w", method, ctx.Err())
	}
}

func (c *conn) close() {
	c.cancel()
	c.ws.CloseNow()
}
