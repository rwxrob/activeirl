// Command activeirld runs next to OBS, bridges obs-websocket to the
// ActiveIRL Android app, and serves an authenticated WebSocket API.
package main

import (
	"context"
	"crypto/subtle"
	"encoding/json"
	"flag"
	"log"
	"net/http"
	"os"
	"time"

	"github.com/coder/websocket"
	"github.com/rwxrob/activeirl/daemon/internal/obs"
	"github.com/rwxrob/activeirl/daemon/internal/protocol"
)

func main() {
	listen := flag.String("listen", "127.0.0.1:8750", "address for the app-facing API")
	obsURL := flag.String("obs", "ws://127.0.0.1:4455", "obs-websocket URL")
	flag.Parse()

	token := os.Getenv("ACTIVEIRL_TOKEN")
	if token == "" {
		log.Fatal("ACTIVEIRL_TOKEN must be set")
	}
	ctx := context.Background()
	o, err := obs.Dial(ctx, *obsURL, os.Getenv("OBS_PASSWORD"))
	if err != nil {
		log.Fatalf("obs: %v", err)
	}
	defer o.Close()

	http.HandleFunc("/ws", func(w http.ResponseWriter, r *http.Request) {
		got := r.Header.Get("Authorization")
		want := "Bearer " + token
		if subtle.ConstantTimeCompare([]byte(got), []byte(want)) != 1 {
			http.Error(w, "unauthorized", http.StatusUnauthorized)
			return
		}
		conn, err := websocket.Accept(w, r, nil)
		if err != nil {
			return
		}
		serve(r.Context(), conn, o)
	})
	log.Printf("activeirld listening on %s", *listen)
	log.Fatal(http.ListenAndServe(*listen, nil))
}

func serve(ctx context.Context, conn *websocket.Conn, o *obs.Client) {
	defer conn.CloseNow()
	for {
		_, b, err := conn.Read(ctx)
		if err != nil {
			return
		}
		var m protocol.Message
		if json.Unmarshal(b, &m) != nil {
			continue
		}
		reply := protocol.Message{ID: m.ID, Type: protocol.TypeResult}
		cctx, cancel := context.WithTimeout(ctx, 5*time.Second)
		data, err := handle(cctx, o, m)
		cancel()
		if err != nil {
			reply.Error = err.Error()
		} else {
			reply.Data = data
		}
		out, _ := json.Marshal(reply)
		if conn.Write(ctx, websocket.MessageText, out) != nil {
			return
		}
	}
}

func handle(ctx context.Context, o *obs.Client, m protocol.Message) (json.RawMessage, error) {
	switch m.Type {
	case protocol.CmdSceneList:
		return o.Call(ctx, "GetSceneList", nil)
	case protocol.CmdSceneSet:
		var r protocol.SceneSetRequest
		if err := json.Unmarshal(m.Data, &r); err != nil {
			return nil, err
		}
		return o.Call(ctx, "SetCurrentProgramScene", map[string]any{"sceneName": r.Name})
	case protocol.CmdStreamStart:
		return o.Call(ctx, "StartStream", nil)
	case protocol.CmdStreamStop:
		return o.Call(ctx, "StopStream", nil)
	case protocol.CmdRecordStart:
		return o.Call(ctx, "StartRecord", nil)
	case protocol.CmdRecordStop:
		return o.Call(ctx, "StopRecord", nil)
	case protocol.CmdInputMute:
		var r protocol.InputMuteRequest
		if err := json.Unmarshal(m.Data, &r); err != nil {
			return nil, err
		}
		return o.Call(ctx, "SetInputMute", map[string]any{"inputName": r.Input, "inputMuted": r.Muted})
	case protocol.CmdStatus:
		return o.Call(ctx, "GetStreamStatus", nil)
	}
	return nil, errUnknown(m.Type)
}

type errUnknown string

func (e errUnknown) Error() string { return "unknown command: " + string(e) }
