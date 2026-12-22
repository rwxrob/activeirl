package setup

import (
	"bufio"
	"bytes"
	"errors"
	"strings"
	"testing"

	"github.com/rwxrob/activeirl/internal/obs/obstest"
)

type memStore map[string]string

func (m memStore) Get(k string) (string, error) { return m[k], nil }
func (m memStore) Set(k, v string) error        { m[k] = v; return nil }

// testEnv builds an env that talks to a fake OBS. answers are the lines typed
// at yes/no questions, and passwords are the hidden entries, in order.
func testEnv(t *testing.T, srv *obstest.Server, st memStore, answers string, passwords ...string) (*env, *bytes.Buffer) {
	t.Helper()
	out := &bytes.Buffer{}
	i := 0
	return &env{
		in:     bufio.NewReader(strings.NewReader(answers)),
		out:    out,
		secret: &bytes.Buffer{},
		store:  st,
		where:  "/tmp/settings",
		password: func(string) (string, error) {
			if i >= len(passwords) {
				return "", errors.New("asked for more passwords than the test gave")
			}
			p := passwords[i]
			i++
			return p, nil
		},
		reach: func(string) error { return nil },
		check: func(_ string, pw string) error { return checkOBS(srv.URL, pw) },
	}, out
}

func start(t *testing.T, password string) *obstest.Server {
	t.Helper()
	srv := obstest.Start(password)
	t.Cleanup(srv.Close)
	t.Setenv("ACTIVEIRL_OBS", "ws://127.0.0.1:4455") // loopback, checked by netguard
	return srv
}

func TestFreshSetup(t *testing.T) {
	srv := start(t, "hunter2")
	st := memStore{}
	e, out := testEnv(t, srv, st, "", "hunter2")
	if err := run(e); err != nil {
		t.Fatal(err)
	}
	if st[keyOBSPassword] != "hunter2" {
		t.Errorf("password not saved: %q", st[keyOBSPassword])
	}
	if len(st[keyToken]) != 64 {
		t.Errorf("token = %q, want 64 hex characters", st[keyToken])
	}
	for _, secret := range []string{"hunter2", st[keyToken]} {
		if strings.Contains(out.String(), secret) {
			t.Errorf("output leaks a secret: %s", out)
		}
	}
}

func TestWrongThenRightPassword(t *testing.T) {
	srv := start(t, "right")
	st := memStore{}
	e, out := testEnv(t, srv, st, "", "wrong", "right")
	if err := run(e); err != nil {
		t.Fatal(err)
	}
	if st[keyOBSPassword] != "right" {
		t.Errorf("saved %q", st[keyOBSPassword])
	}
	if !strings.Contains(out.String(), "refused that password") {
		t.Errorf("no refusal message: %s", out)
	}
}

func TestThreeWrongPasswordsStopsAndSavesNothing(t *testing.T) {
	srv := start(t, "right")
	st := memStore{}
	e, _ := testEnv(t, srv, st, "", "a", "b", "c")
	if err := run(e); err == nil {
		t.Fatal("want an error after three wrong passwords")
	}
	if len(st) != 0 {
		t.Errorf("saved something despite failing: %v", st)
	}
}

func TestOBSNotReachable(t *testing.T) {
	srv := start(t, "pw")
	st := memStore{}
	e, out := testEnv(t, srv, st, "", "pw")
	e.reach = func(string) error { return errors.New("connection refused") }
	if err := run(e); err == nil {
		t.Fatal("want an error")
	}
	if len(st) != 0 {
		t.Errorf("saved something: %v", st)
	}
	if !strings.Contains(out.String(), "WebSocket Server Settings") {
		t.Errorf("no instructions for enabling OBS's server: %s", out)
	}
}

func TestKeepsSavedPasswordAndToken(t *testing.T) {
	srv := start(t, "pw")
	st := memStore{keyOBSPassword: "pw", keyToken: "existing-token"}
	e, _ := testEnv(t, srv, st, "y\n") // keep the saved password; no hidden entry given
	if err := run(e); err != nil {
		t.Fatal(err)
	}
	if st[keyToken] != "existing-token" {
		t.Errorf("token changed to %q", st[keyToken])
	}
}

func TestSavedPasswordRefusedAsksAgain(t *testing.T) {
	srv := start(t, "new-pw")
	st := memStore{keyOBSPassword: "old-pw", keyToken: "t"}
	e, _ := testEnv(t, srv, st, "y\n", "new-pw")
	if err := run(e); err != nil {
		t.Fatal(err)
	}
	if st[keyOBSPassword] != "new-pw" {
		t.Errorf("password = %q", st[keyOBSPassword])
	}
}

func TestOBSWithoutPasswordWarns(t *testing.T) {
	srv := start(t, "")
	st := memStore{}
	e, out := testEnv(t, srv, st, "")
	if err := run(e); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out.String(), "no WebSocket password") {
		t.Errorf("no warning: %s", out)
	}
	if _, ok := st[keyOBSPassword]; ok {
		t.Error("saved a password when OBS has none")
	}
}

func TestRefusesNonLoopbackOBS(t *testing.T) {
	srv := start(t, "pw")
	t.Setenv("ACTIVEIRL_OBS", "ws://192.168.1.9:4455")
	e, _ := testEnv(t, srv, memStore{}, "", "pw")
	if err := run(e); err == nil {
		t.Fatal("want netguard to refuse a non-loopback OBS address")
	}
}

func shown(e *env) string { return e.secret.(*bytes.Buffer).String() }

func TestShowToken(t *testing.T) {
	st := memStore{keyToken: "secret-token"}
	e, out := testEnv(t, nil, st, "n\n")
	if err := showToken(e); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(out.String(), "secret-token") || strings.Contains(shown(e), "secret-token") {
		t.Error("token shown after the owner said the screen is not private")
	}

	e, out = testEnv(t, nil, st, "y\n")
	if err := showToken(e); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(shown(e), "secret-token") {
		t.Error("token not shown on the terminal after confirmation")
	}
	// out is what ends up in the log file, so the token must never be in it
	if strings.Contains(out.String(), "secret-token") {
		t.Error("the token leaked into the normal output, which is logged")
	}

	e, _ = testEnv(t, nil, memStore{}, "y\n")
	if err := showToken(e); err == nil {
		t.Error("want an error when there is no token")
	}
}

func TestNewToken(t *testing.T) {
	st := memStore{keyToken: "old"}
	e, _ := testEnv(t, nil, st, "n\n")
	if err := newToken(e); err != nil || st[keyToken] != "old" {
		t.Fatalf("declined: err=%v token=%q", err, st[keyToken])
	}
	e, out := testEnv(t, nil, st, "y\n")
	if err := newToken(e); err != nil {
		t.Fatal(err)
	}
	if st[keyToken] == "old" || len(st[keyToken]) != 64 {
		t.Errorf("token = %q", st[keyToken])
	}
	if strings.Contains(out.String(), st[keyToken]) || strings.Contains(shown(e), st[keyToken]) {
		t.Error("new token was displayed")
	}
}
