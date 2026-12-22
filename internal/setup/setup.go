// Package setup is "activeirld setup": a one-time, safe-to-repeat command that
// connects the daemon to OBS and stores the settings, so nobody has to handle
// secrets by hand. It only ever makes read-only requests to OBS.
package setup

import (
	"bufio"
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"net"
	"net/url"
	"os"
	"strings"
	"time"

	"github.com/rwxrob/activeirl/internal/logfile"
	"github.com/rwxrob/activeirl/internal/netguard"
	"github.com/rwxrob/activeirl/internal/obs"
	"github.com/rwxrob/activeirl/internal/settings"
	"github.com/rwxrob/bonzai"
	"github.com/rwxrob/bonzai/cmds/help"
	"github.com/rwxrob/bonzai/comp"
	"github.com/rwxrob/bonzai/term"
	"github.com/rwxrob/bonzai/vars"
)

// Settings keys. They match what the daemon and the command line tool read.
const (
	keyOBSAddr     = "OBSWSAddr"
	keyOBSPassword = "OBSPassword"
	keyToken       = "Token"
	// the address the daemon connects to in order to reach OBS: always a literal
	// loopback address. 0.0.0.0 is a wildcard for listening, not somewhere to
	// connect to, and netguard refuses it.
	defaultOBSAddr = "ws://127.0.0.1:4455"
)

// store is the part of the bonzai vars store that setup needs.
type store interface {
	Get(key string) (string, error)
	Set(key, value string) error
}

// env holds everything setup touches, so tests can replace it.
type env struct {
	in       *bufio.Reader
	out      io.Writer // normal output: terminal and log
	secret   io.Writer // for showing a secret: the terminal only, never the log
	store    store
	where    string                              // settings file, for messages
	password func(prompt string) (string, error) // hidden input
	reach    func(obsURL string) error           // is anything listening
	check    func(obsURL, password string) error // handshake and one read-only request
}

var Cmd = &bonzai.Cmd{
	Name:   "setup",
	Short:  "connect to OBS and store the settings",
	Comp:   comp.Cmds,
	Cmds:   []*bonzai.Cmd{help.Cmd.AsHidden(), showTokenCmd, newTokenCmd},
	NoArgs: true,
	Long: `
Run this once, on the machine where OBS runs, and again whenever something
changes. It is safe to repeat and never changes the stream.

It checks that OBS's WebSocket server is reachable on this machine, asks for the
OBS WebSocket password (typed hidden, never shown or logged), tests it with a
read-only request, makes a random token for your devices, and saves both in the
settings file shared by activeirld and the activeirl command. The token is not
printed. To see it for pairing a device, run "activeirld setup token".`,
	Do: logfile.Logged("setup", func(*bonzai.Cmd, ...string) error { return run(realEnv()) }),
}

var showTokenCmd = &bonzai.Cmd{
	Name:   "token",
	Short:  "show the token, to pair a device",
	NoArgs: true,
	Do:     logfile.Logged("setup token", func(*bonzai.Cmd, ...string) error { return showToken(realEnv()) }),
}

var newTokenCmd = &bonzai.Cmd{
	Name:   "rotate",
	Short:  "replace the token with a new one",
	NoArgs: true,
	Do:     logfile.Logged("setup rotate", func(*bonzai.Cmd, ...string) error { return newToken(realEnv()) }),
}

func realEnv() *env {
	where, _ := settings.Path()
	return &env{
		in:       bufio.NewReader(os.Stdin),
		out:      logfile.Out,
		secret:   os.Stdout,
		store:    vars.Data,
		where:    where,
		password: readPassword,
		reach:    reach,
		check:    checkOBS,
	}
}

func readPassword(prompt string) (string, error) {
	// bonzai's PromptHide stops the whole program on a bad terminal, so check
	// first and give a clear message instead
	if fi, err := os.Stdin.Stat(); err != nil || fi.Mode()&os.ModeCharDevice == 0 {
		return "", errors.New("setup needs a terminal to ask for the password")
	}
	pw := term.PromptHide("%s", prompt)
	fmt.Fprintln(os.Stdout)
	return pw, nil
}

func reach(obsURL string) error {
	u, err := url.Parse(obsURL)
	if err != nil {
		return err
	}
	port := u.Port()
	if port == "" {
		port = "80"
	}
	c, err := net.DialTimeout("tcp", net.JoinHostPort(u.Hostname(), port), 3*time.Second)
	if err != nil {
		return err
	}
	return c.Close()
}

// checkOBS does the authentication handshake and one read-only request.
func checkOBS(obsURL, password string) error {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	c, err := obs.Dial(ctx, obsURL, password)
	if err != nil {
		return err
	}
	defer c.Close()
	_, err = c.Call(ctx, "GetStreamStatus", nil)
	return err
}

// refused reports whether err looks like OBS rejecting the password.
func refused(err error) bool {
	s := err.Error()
	return strings.Contains(s, "4009") || strings.Contains(strings.ToLower(s), "authentication")
}

func (e *env) say(format string, a ...any) { fmt.Fprintf(e.out, format+"\n", a...) }

// yes asks a question and returns the answer. An empty answer means def.
func (e *env) yes(question string, def bool) bool {
	hint := "[y/N]"
	if def {
		hint = "[Y/n]"
	}
	fmt.Fprintf(e.out, "%s %s ", question, hint)
	line, _ := e.in.ReadString('\n')
	switch strings.ToLower(strings.TrimSpace(line)) {
	case "y", "yes":
		return true
	case "n", "no":
		return false
	}
	return def
}

func newSecret() (string, error) {
	b := make([]byte, 32)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return hex.EncodeToString(b), nil
}

func run(e *env) error {
	obsURL := vars.Fetch("ACTIVEIRL_OBS", keyOBSAddr, defaultOBSAddr)
	if err := netguard.CheckDialURL(obsURL); err != nil {
		return err
	}

	e.say("ActiveIRL setup. Nothing here changes your stream.")
	e.say("")
	e.say("Checking that OBS is listening at %s ...", obsURL)
	if err := e.reach(obsURL); err != nil {
		e.say("")
		e.say("OBS is not answering. In OBS, open Tools, then WebSocket Server Settings,")
		e.say("tick \"Enable WebSocket server\", set a password, and click Apply.")
		e.say("Then run this again. (OBS must be running on this machine.)")
		return errors.New("OBS is not reachable")
	}
	e.say("OBS is listening.")

	password, err := e.choosePassword(obsURL)
	if err != nil {
		return err
	}
	if password != "" {
		if err := e.store.Set(keyOBSPassword, password); err != nil {
			return err
		}
	}

	if tok, _ := e.store.Get(keyToken); tok == "" {
		t, err := newSecret()
		if err != nil {
			return err
		}
		if err := e.store.Set(keyToken, t); err != nil {
			return err
		}
		e.say("Made a new token for your devices.")
	} else {
		e.say("Kept your existing token.")
	}

	e.say("")
	e.say("Saved in %s.", e.where)
	e.say("The password and token are stored there and were not displayed.")
	e.say("")
	e.say("Next: start the daemon with \"activeirld\".")
	e.say("To pair a device, run \"activeirld setup token\" somewhere private.")
	return nil
}

// choosePassword finds a working OBS password and returns it. It returns an
// empty string when OBS has no password set.
func (e *env) choosePassword(obsURL string) (string, error) {
	// OBS with no password at all
	if err := e.check(obsURL, ""); err == nil {
		e.say("")
		e.say("Warning: OBS has no WebSocket password. Any program on this machine can")
		e.say("control OBS. Setting one in OBS (Tools, WebSocket Server Settings) is")
		e.say("strongly recommended, then run this again.")
		return "", nil
	}

	if saved, _ := e.store.Get(keyOBSPassword); saved != "" {
		if e.yes("A password is already saved. Keep it?", true) {
			if err := e.check(obsURL, saved); err == nil {
				e.say("It works.")
				return saved, nil
			}
			e.say("OBS refused the saved password, so let's enter it again.")
		}
	}

	for attempt := 1; attempt <= 3; attempt++ {
		pw, err := e.password("OBS WebSocket password (hidden): ")
		if err != nil {
			return "", err
		}
		err = e.check(obsURL, pw)
		if err == nil {
			e.say("OBS accepted the password.")
			return pw, nil
		}
		if refused(err) {
			e.say("OBS refused that password. Try again (%d of 3).", attempt)
		} else {
			return "", fmt.Errorf("could not talk to OBS: %w", err)
		}
	}
	return "", errors.New("OBS refused the password three times")
}

func showToken(e *env) error {
	tok, _ := e.store.Get(keyToken)
	if tok == "" {
		return errors.New("there is no token yet; run \"activeirld setup\" first")
	}
	e.say("This shows a secret on screen. Do not do this while streaming or sharing your screen.")
	if !e.yes("Is your screen private right now?", false) {
		e.say("Not shown.")
		return nil
	}
	fmt.Fprintln(e.secret, tok) // not e.say: that output is logged
	return nil
}

func newToken(e *env) error {
	e.say("A new token stops every paired device and the activeirl command until they are given it.")
	if !e.yes("Make a new token?", false) {
		e.say("Nothing changed.")
		return nil
	}
	t, err := newSecret()
	if err != nil {
		return err
	}
	if err := e.store.Set(keyToken, t); err != nil {
		return err
	}
	e.say("Done. The new token was not displayed; use \"activeirld setup token\" to see it.")
	return nil
}
