package logfile

import (
	"bytes"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/rwxrob/bonzai"
)

func at(s string) func() time.Time {
	return func() time.Time {
		t, err := time.ParseInLocation("2006-01-02 15:04", s, time.Local)
		if err != nil {
			panic(err)
		}
		return t
	}
}

func read(t *testing.T, path string) string {
	t.Helper()
	b, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

func TestDailyStartsANewFileEachDay(t *testing.T) {
	dir := t.TempDir()
	now := at("2026-12-22 23:59")
	d := &Daily{Dir: dir, Prog: "activeirld", Now: func() time.Time { return now() }}
	d.Write([]byte("before midnight\n"))
	now = at("2026-12-23 00:01")
	d.Write([]byte("after midnight\n"))

	if got := read(t, filepath.Join(dir, "activeirld-2026-12-22.log")); got != "before midnight\n" {
		t.Errorf("first day = %q", got)
	}
	if got := read(t, filepath.Join(dir, "activeirld-2026-12-23.log")); got != "after midnight\n" {
		t.Errorf("second day = %q", got)
	}
}

func TestDailyAppendsOnRestart(t *testing.T) {
	dir := t.TempDir()
	now := at("2026-12-22 10:00")
	for _, msg := range []string{"first run\n", "second run\n"} {
		d := &Daily{Dir: dir, Prog: "activeirl", Now: now}
		d.Write([]byte(msg))
	}
	if got := read(t, filepath.Join(dir, "activeirl-2026-12-22.log")); got != "first run\nsecond run\n" {
		t.Errorf("got %q", got)
	}
}

func TestPrivatePermissions(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "logs")
	d := &Daily{Dir: dir, Prog: "activeirld", Now: at("2026-12-22 10:00")}
	d.Write([]byte("x\n"))
	if fi, err := os.Stat(dir); err != nil || fi.Mode().Perm() != 0o700 {
		t.Errorf("dir perms = %v %v", fi, err)
	}
	fi, err := os.Stat(filepath.Join(dir, "activeirld-2026-12-22.log"))
	if err != nil || fi.Mode().Perm() != 0o600 {
		t.Errorf("file perms = %v %v", fi, err)
	}
}

func TestPrunesOldLogsOfThisProgramOnly(t *testing.T) {
	dir := t.TempDir()
	mk := func(name string) { os.WriteFile(filepath.Join(dir, name), []byte("x"), 0o600) }
	mk("activeirld-2026-11-01.log") // old, ours
	mk("activeirld-2026-12-20.log") // recent, ours
	mk("activeirl-2026-11-01.log")  // old, but the other program's
	mk("notes.txt")                 // not a log
	d := &Daily{Dir: dir, Prog: "activeirld", Now: at("2026-12-22 10:00")}
	d.Write([]byte("hello\n"))

	exists := func(n string) bool { _, err := os.Stat(filepath.Join(dir, n)); return err == nil }
	if exists("activeirld-2026-11-01.log") {
		t.Error("old log of this program was not deleted")
	}
	for _, n := range []string{"activeirld-2026-12-20.log", "activeirl-2026-11-01.log", "notes.txt", "activeirld-2026-12-22.log"} {
		if !exists(n) {
			t.Errorf("%s was deleted but should have been kept", n)
		}
	}
}

func TestStamperPutsATimeOnEveryLine(t *testing.T) {
	var buf bytes.Buffer
	s := &stamper{w: &buf, atStart: true, now: at("2026-12-22 10:30")}
	s.Write([]byte("one\ntw"))
	s.Write([]byte("o\nthree\n"))
	want := "2026/12/22 10:30:00 one\n2026/12/22 10:30:00 two\n2026/12/22 10:30:00 three\n"
	if buf.String() != want {
		t.Errorf("got\n%q\nwant\n%q", buf.String(), want)
	}
}

func TestLogged(t *testing.T) {
	var buf bytes.Buffer
	fileOnly = &buf
	defer func() { fileOnly = nil }()

	failing := Logged("scene", func(*bonzai.Cmd, ...string) error { return errors.New("boom") })
	if err := failing(nil, "set", "BRB"); err == nil || !strings.Contains(err.Error(), "boom") {
		t.Errorf("the error must be passed through: %v", err)
	}
	ok := Logged("status", func(*bonzai.Cmd, ...string) error { return nil })
	if err := ok(nil); err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"scene: start [set BRB]", "scene: failed: boom", "status: start []", "status: done"} {
		if !strings.Contains(buf.String(), want) {
			t.Errorf("log lacks %q:\n%s", want, buf.String())
		}
	}
}

func TestLogfIsQuietWithoutAnOpenLog(t *testing.T) {
	fileOnly = nil
	Logf("nothing should happen, and nothing should crash") // must not panic
}
