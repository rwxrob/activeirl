// Package obs is a minimal obs-websocket v5 client.
package obs

import (
	"context"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"strconv"
	"sync"
	"sync/atomic"

	"github.com/coder/websocket"
)

type frame struct {
	Op int             `json:"op"`
	D  json.RawMessage `json:"d"`
}

type Client struct {
	conn    *websocket.Conn
	nextID  atomic.Uint64
	mu      sync.Mutex
	pending map[string]chan json.RawMessage
	// Events receives raw obs-websocket Event payloads (op 5).
	Events chan json.RawMessage
}

// Dial connects to obs-websocket (e.g. ws://127.0.0.1:4455) and performs
// the v5 Hello/Identify handshake.
func Dial(ctx context.Context, url, password string) (*Client, error) {
	conn, _, err := websocket.Dial(ctx, url, nil)
	if err != nil {
		return nil, err
	}
	c := &Client{
		conn:    conn,
		pending: map[string]chan json.RawMessage{},
		Events:  make(chan json.RawMessage, 64),
	}

	var hello struct {
		Auth *struct {
			Challenge string `json:"challenge"`
			Salt      string `json:"salt"`
		} `json:"authentication"`
	}
	if err := c.readOp(ctx, 0, &hello); err != nil {
		return nil, err
	}
	identify := map[string]any{"rpcVersion": 1, "eventSubscriptions": 0xFFF}
	if hello.Auth != nil {
		identify["authentication"] = authString(password, hello.Auth.Salt, hello.Auth.Challenge)
	}
	if err := c.write(ctx, 1, identify); err != nil {
		return nil, err
	}
	if err := c.readOp(ctx, 2, nil); err != nil {
		return nil, err
	}
	go c.readLoop(context.Background())
	return c, nil
}

func authString(password, salt, challenge string) string {
	h := sha256.Sum256([]byte(password + salt))
	secret := base64.StdEncoding.EncodeToString(h[:])
	h = sha256.Sum256([]byte(secret + challenge))
	return base64.StdEncoding.EncodeToString(h[:])
}

func (c *Client) write(ctx context.Context, op int, d any) error {
	b, err := json.Marshal(map[string]any{"op": op, "d": d})
	if err != nil {
		return err
	}
	return c.conn.Write(ctx, websocket.MessageText, b)
}

func (c *Client) readOp(ctx context.Context, want int, out any) error {
	_, b, err := c.conn.Read(ctx)
	if err != nil {
		return err
	}
	var f frame
	if err := json.Unmarshal(b, &f); err != nil {
		return err
	}
	if f.Op != want {
		return fmt.Errorf("obs: expected op %d, got %d", want, f.Op)
	}
	if out != nil {
		return json.Unmarshal(f.D, out)
	}
	return nil
}

func (c *Client) readLoop(ctx context.Context) {
	defer close(c.Events)
	for {
		_, b, err := c.conn.Read(ctx)
		if err != nil {
			return
		}
		var f frame
		if json.Unmarshal(b, &f) != nil {
			continue
		}
		switch f.Op {
		case 5:
			select {
			case c.Events <- f.D:
			default: // drop if the consumer is slow
			}
		case 7:
			var r struct {
				RequestID string `json:"requestId"`
			}
			json.Unmarshal(f.D, &r)
			c.mu.Lock()
			ch := c.pending[r.RequestID]
			delete(c.pending, r.RequestID)
			c.mu.Unlock()
			if ch != nil {
				ch <- f.D
			}
		}
	}
}

// Call sends an obs-websocket request and returns its responseData.
func (c *Client) Call(ctx context.Context, reqType string, data any) (json.RawMessage, error) {
	id := strconv.FormatUint(c.nextID.Add(1), 10)
	ch := make(chan json.RawMessage, 1)
	c.mu.Lock()
	c.pending[id] = ch
	c.mu.Unlock()

	err := c.write(ctx, 6, map[string]any{
		"requestType": reqType, "requestId": id, "requestData": data,
	})
	if err != nil {
		return nil, err
	}
	select {
	case <-ctx.Done():
		return nil, ctx.Err()
	case raw := <-ch:
		var r struct {
			Status struct {
				Result  bool   `json:"result"`
				Comment string `json:"comment"`
			} `json:"requestStatus"`
			Data json.RawMessage `json:"responseData"`
		}
		if err := json.Unmarshal(raw, &r); err != nil {
			return nil, err
		}
		if !r.Status.Result {
			return nil, fmt.Errorf("obs: %s: %s", reqType, r.Status.Comment)
		}
		return r.Data, nil
	}
}

func (c *Client) Close() error { return c.conn.Close(websocket.StatusNormalClosure, "") }
