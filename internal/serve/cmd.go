// Package serve is the activeirld daemon: it holds the obs-websocket
// connection and serves the authenticated app-facing WebSocket API.
package serve

import (
	"context"
	"crypto/subtle"
	"encoding/json"
	"fmt"
	"log"
	"net"
	"net/http"
	"sync"
	"time"

	"github.com/coder/websocket"
	"github.com/rwxrob/activeirl/internal/logfile"
	"github.com/rwxrob/activeirl/internal/netguard"
	"github.com/rwxrob/activeirl/internal/obs"
	"github.com/rwxrob/activeirl/internal/protocol"
	"github.com/rwxrob/bonzai"
	"github.com/rwxrob/bonzai/cmds/help"
	"github.com/rwxrob/bonzai/comp"
	"github.com/rwxrob/bonzai/vars"
)

var Cmd = &bonzai.Cmd{
	Name:   "serve",
	Short:  "run the daemon in the foreground",
	Comp:   comp.Cmds,
	Cmds:   []*bonzai.Cmd{help.Cmd.AsHidden()},
	NoArgs: true,
	Long: `
Connects to OBS (obs-websocket v5) and serves the app-facing WebSocket
API at /ws. Run "activeirld setup" first. Settings are bonzai vars, shared with the
activeirl command (see "activeirl var"), each with an
environment variable that overrides it:

    Listen       ACTIVEIRL_LISTEN   where to listen        (private:8750)
    OBSWSAddr    ACTIVEIRL_OBS      obs-websocket URL      (ws://127.0.0.1:4455)
    OBSPassword  OBS_PASSWORD       obs-websocket password
    Token        ACTIVEIRL_TOKEN    bearer token (required)

"private:PORT" means every loopback and private address this machine has,
found at startup and checked again while running. A single host:port is also
accepted. The daemon only connects out to loopback and only listens on loopback or
private home-network addresses; anything else is refused at startup.`,
	Do: logfile.Logged("serve", func(_ *bonzai.Cmd, _ ...string) error { return run() }),
}

func run() error {
	listen := vars.Fetch("ACTIVEIRL_LISTEN", "Listen", "private:8750")
	obsURL := vars.Fetch("ACTIVEIRL_OBS", "OBSWSAddr", "ws://127.0.0.1:4455")
	token := vars.Fetch("ACTIVEIRL_TOKEN", "Token", "")
	password := vars.Fetch("OBS_PASSWORD", "OBSPassword", "")

	if token == "" {
		return fmt.Errorf("no token: run \"activeirld setup\" first")
	}
	if _, err := netguard.ResolveListen(listen); err != nil {
		return err
	}
	if err := netguard.CheckDialURL(obsURL); err != nil {
		return err
	}

	dialCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	o, err := obs.Dial(dialCtx, obsURL, password)
	if err == nil {
		log.Printf("connected to OBS at %s", obsURL)
	}
	if err != nil {
		return fmt.Errorf("obs: %w", err)
	}
	defer o.Close()

	mux := http.NewServeMux()
	mux.HandleFunc("/ws", func(w http.ResponseWriter, r *http.Request) {
		got := r.Header.Get("Authorization")
		want := "Bearer " + token
		if subtle.ConstantTimeCompare([]byte(got), []byte(want)) != 1 {
			log.Printf("rejected connection from %s: missing or wrong token", r.RemoteAddr)
			http.Error(w, "unauthorized", http.StatusUnauthorized)
			return
		}
		conn, err := websocket.Accept(w, r, nil)
		if err != nil {
			return
		}
		log.Printf("client connected from %s", r.RemoteAddr)
		serveConn(r.Context(), conn, o, r.RemoteAddr)
		log.Printf("client %s disconnected", r.RemoteAddr)
	})
	return listenAll(listen, mux)
}

func serveConn(ctx context.Context, conn *websocket.Conn, o *obs.Client, remote string) {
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
		// The log records what was asked and how it ended. No command today
		// carries a secret in its data; if one ever does, leave its data out.
		if err != nil {
			reply.Error = err.Error()
			log.Printf("%s: %s id=%s data=%s failed: %v", remote, m.Type, m.ID, short(m.Data), err)
		} else {
			reply.Data = data
			log.Printf("%s: %s id=%s data=%s ok", remote, m.Type, m.ID, short(m.Data))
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
	return nil, fmt.Errorf("unknown command: %s", m.Type)
}

// listenAll serves h on every address the listen setting resolves to. For
// "private:PORT" the addresses are looked up again every 30 seconds, so a new
// network address (a new DHCP lease, a different Wi-Fi) is picked up without a
// restart. It only returns on a fatal error, or when an explicit address is
// given and its listener ends.
func listenAll(spec string, h http.Handler) error {
	var mu sync.Mutex
	active := map[string]bool{}

	start := func() error {
		addrs, err := netguard.ResolveListen(spec)
		if err != nil {
			return err
		}
		for _, a := range addrs {
			mu.Lock()
			already := active[a]
			mu.Unlock()
			if already {
				continue
			}
			ln, err := net.Listen("tcp", a)
			if err != nil {
				log.Printf("activeirld: cannot listen on %s: %v", a, err)
				continue
			}
			mu.Lock()
			active[a] = true
			mu.Unlock()
			log.Printf("activeirld listening on %s", a)
			go func() {
				err := (&http.Server{Handler: h, ReadHeaderTimeout: 10 * time.Second}).Serve(ln)
				mu.Lock()
				delete(active, a)
				mu.Unlock()
				log.Printf("activeirld stopped listening on %s: %v", a, err)
			}()
		}
		return nil
	}

	if err := start(); err != nil {
		return err
	}
	mu.Lock()
	n := len(active)
	mu.Unlock()
	if n == 0 {
		return fmt.Errorf("could not listen on any address for %q", spec)
	}

	for range time.Tick(30 * time.Second) {
		if err := start(); err != nil {
			log.Printf("activeirld: %v", err)
		}
		mu.Lock()
		n := len(active)
		mu.Unlock()
		if n == 0 {
			return fmt.Errorf("no listening address left for %q", spec)
		}
	}
	return nil
}

// short returns raw as a one-line string of at most 120 characters, for logs.
func short(raw json.RawMessage) string {
	if len(raw) == 0 {
		return "-"
	}
	s := string(raw)
	if len(s) > 120 {
		s = s[:120] + "..."
	}
	return s
}
