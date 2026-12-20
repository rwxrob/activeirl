// Package client is the thin API client behind the activeirl command. It
// only sends the commands in protocol/protocol.md and returns the replies.
package client

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"
	"sync/atomic"

	"github.com/coder/websocket"
	"github.com/rwxrob/activeirl/internal/protocol"
)

type Client struct {
	conn   *websocket.Conn
	nextID atomic.Uint64
}

// Dial connects to the daemon's /ws endpoint with a bearer token.
func Dial(ctx context.Context, url, token string) (*Client, error) {
	h := http.Header{}
	h.Set("Authorization", "Bearer "+token)
	conn, _, err := websocket.Dial(ctx, url, &websocket.DialOptions{HTTPHeader: h})
	if err != nil {
		return nil, err
	}
	return &Client{conn: conn}, nil
}

// Call sends one command and returns the data of its reply.
func (c *Client) Call(ctx context.Context, cmdType string, data any) (json.RawMessage, error) {
	id := strconv.FormatUint(c.nextID.Add(1), 10)
	msg := protocol.Message{ID: id, Type: cmdType}
	if data != nil {
		b, err := json.Marshal(data)
		if err != nil {
			return nil, err
		}
		msg.Data = b
	}
	out, err := json.Marshal(msg)
	if err != nil {
		return nil, err
	}
	if err := c.conn.Write(ctx, websocket.MessageText, out); err != nil {
		return nil, err
	}
	for {
		_, b, err := c.conn.Read(ctx)
		if err != nil {
			return nil, err
		}
		var reply protocol.Message
		if json.Unmarshal(b, &reply) != nil || reply.ID != id {
			continue // events and other replies are not ours
		}
		if reply.Error != "" {
			return nil, fmt.Errorf("%s", reply.Error)
		}
		return reply.Data, nil
	}
}

func (c *Client) Close() error { return c.conn.Close(websocket.StatusNormalClosure, "") }
