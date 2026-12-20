// Package obstest is a tiny fake obs-websocket v5 server for tests. It does the
// real authentication handshake and answers GetStreamStatus and GetVersion, and
// nothing else, so no test ever needs a live OBS.
package obstest

import (
	"context"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"

	"github.com/coder/websocket"
)

type Server struct {
	// URL is the ws:// address to dial.
	URL string
	srv *httptest.Server
}

func (s *Server) Close() { s.srv.Close() }

const (
	challenge = "test-challenge"
	salt      = "test-salt"
)

func expected(password string) string {
	h := sha256.Sum256([]byte(password + salt))
	secret := base64.StdEncoding.EncodeToString(h[:])
	h = sha256.Sum256([]byte(secret + challenge))
	return base64.StdEncoding.EncodeToString(h[:])
}

// Start serves on a loopback port. An empty password means OBS has no
// authentication turned on.
func Start(password string) *Server {
	s := &Server{}
	s.srv = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		conn, err := websocket.Accept(w, r, nil)
		if err != nil {
			return
		}
		defer conn.CloseNow()
		serve(r.Context(), conn, password)
	}))
	s.URL = "ws" + strings.TrimPrefix(s.srv.URL, "http")
	return s
}

func send(ctx context.Context, c *websocket.Conn, op int, d any) error {
	b, _ := json.Marshal(map[string]any{"op": op, "d": d})
	return c.Write(ctx, websocket.MessageText, b)
}

func serve(ctx context.Context, c *websocket.Conn, password string) {
	hello := map[string]any{"obsWebSocketVersion": "5.5.0", "rpcVersion": 1}
	if password != "" {
		hello["authentication"] = map[string]string{"challenge": challenge, "salt": salt}
	}
	if send(ctx, c, 0, hello) != nil {
		return
	}
	var f struct {
		Op int `json:"op"`
		D  struct {
			Authentication string `json:"authentication"`
		} `json:"d"`
	}
	_, b, err := c.Read(ctx)
	if err != nil || json.Unmarshal(b, &f) != nil || f.Op != 1 {
		return
	}
	if password != "" && f.D.Authentication != expected(password) {
		c.Close(4009, "Authentication failed.")
		return
	}
	if send(ctx, c, 2, map[string]any{"negotiatedRpcVersion": 1}) != nil {
		return
	}
	for {
		_, b, err := c.Read(ctx)
		if err != nil {
			return
		}
		var req struct {
			Op int `json:"op"`
			D  struct {
				RequestType string `json:"requestType"`
				RequestID   string `json:"requestId"`
			} `json:"d"`
		}
		if json.Unmarshal(b, &req) != nil || req.Op != 6 {
			continue
		}
		reply := map[string]any{
			"requestType":   req.D.RequestType,
			"requestId":     req.D.RequestID,
			"requestStatus": map[string]any{"result": true, "code": 100},
		}
		switch req.D.RequestType {
		case "GetStreamStatus":
			reply["responseData"] = map[string]any{"outputActive": false}
		case "GetVersion":
			reply["responseData"] = map[string]any{"obsVersion": "test"}
		default:
			reply["requestStatus"] = map[string]any{"result": false, "code": 204, "comment": "unknown request"}
		}
		if send(ctx, c, 7, reply) != nil {
			return
		}
	}
}
