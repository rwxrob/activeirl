// Package logfile gives both programs a daily log file, so what happened is
// always on disk and never has to be pasted from a terminal. One file per
// program per day, named <program>-YYYY-MM-DD.log (local date), in the logs
// folder next to the shared settings. Files older than a couple of weeks are
// deleted.
//
// Nothing secret may be written here: never a token, a password or an
// Authorization header. The files are readable only by their owner.
package logfile

import (
	"fmt"
	"io"
	"log"
	"os"
	"path/filepath"
	"runtime/debug"
	"strings"
	"sync"
	"time"

	"github.com/rwxrob/bonzai"
	"github.com/rwxrob/bonzai/futil"
)

// KeepDays is how many days of logs are kept.
const KeepDays = 14

// Out is where commands print their normal output: the terminal, and the
// log. Until Open is called it is just os.Stdout.
var Out io.Writer = os.Stdout

// fileOnly is the log file alone, for lines that would only be noise on the
// terminal. It is nil until Open succeeds.
var fileOnly io.Writer

// Logf writes one line to the log file only, not to the terminal.
func Logf(format string, a ...any) {
	if fileOnly != nil {
		fmt.Fprintf(fileOnly, format+"\n", a...)
	}
}

// Dir returns the folder the logs are written to.
func Dir() (string, error) {
	state, err := futil.UserStateDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(state, "activeirl", "logs"), nil
}

// Open starts logging for the named program. It points the standard log package
// and Out at both the terminal and today's log file, and keeps following the
// date, starting a new file after midnight. A failure to open the log is
// reported but never stops the program.
func Open(prog string) {
	dir, err := Dir()
	if err != nil {
		log.Printf("logfile: no log folder: %v", err)
		return
	}
	w := &Daily{Dir: dir, Prog: prog, Now: time.Now}
	if err := w.rotate(); err != nil {
		log.Printf("logfile: cannot open the log: %v", err)
		return
	}
	st := &stamper{w: w, atStart: true, now: time.Now}
	log.SetOutput(io.MultiWriter(os.Stderr, st))
	Out = io.MultiWriter(os.Stdout, st)
	fileOnly = st
}

// Daily is a writer to <Dir>/<Prog>-<date>.log that moves to a new file when
// the date changes.
type Daily struct {
	Dir  string
	Prog string
	Now  func() time.Time

	mu   sync.Mutex
	day  string
	file *os.File
}

func (d *Daily) name(day string) string {
	return filepath.Join(d.Dir, d.Prog+"-"+day+".log")
}

func (d *Daily) rotate() error {
	day := d.Now().Format("2006-01-02")
	if d.file != nil && day == d.day {
		return nil
	}
	if err := os.MkdirAll(d.Dir, 0o700); err != nil {
		return err
	}
	f, err := os.OpenFile(d.name(day), os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0o600)
	if err != nil {
		return err
	}
	if d.file != nil {
		d.file.Close()
	}
	d.file, d.day = f, day
	d.prune()
	return nil
}

// prune deletes this program's logs older than KeepDays.
func (d *Daily) prune() {
	cutoff := d.Now().AddDate(0, 0, -KeepDays).Format("2006-01-02")
	entries, err := os.ReadDir(d.Dir)
	if err != nil {
		return
	}
	prefix := d.Prog + "-"
	for _, e := range entries {
		n := e.Name()
		if !strings.HasPrefix(n, prefix) || !strings.HasSuffix(n, ".log") {
			continue
		}
		day := strings.TrimSuffix(strings.TrimPrefix(n, prefix), ".log")
		if _, err := time.Parse("2006-01-02", day); err == nil && day < cutoff {
			os.Remove(filepath.Join(d.Dir, n))
		}
	}
}

// Write implements io.Writer. It never returns an error, so a full disk cannot
// stop the program that is being logged.
func (d *Daily) Write(p []byte) (int, error) {
	d.mu.Lock()
	defer d.mu.Unlock()
	if err := d.rotate(); err == nil {
		d.file.Write(p)
	}
	return len(p), nil
}

// stamper puts a time at the start of every line it passes on.
type stamper struct {
	mu      sync.Mutex
	w       io.Writer
	atStart bool
	now     func() time.Time
}

func (s *stamper) Write(p []byte) (int, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	for _, line := range strings.SplitAfter(string(p), "\n") {
		if line == "" {
			continue
		}
		if s.atStart {
			fmt.Fprint(s.w, s.now().Format("2006/01/02 15:04:05 "))
		}
		fmt.Fprint(s.w, line)
		s.atStart = strings.HasSuffix(line, "\n")
	}
	return len(p), nil
}

// Logged wraps a command's Do function so its start, its arguments and how it
// ended are logged. Only wrap commands whose arguments are never secret.
func Logged(name string, do func(*bonzai.Cmd, ...string) error) func(*bonzai.Cmd, ...string) error {
	return func(x *bonzai.Cmd, args ...string) error {
		Logf("%s: start %v", name, args)
		err := do(x, args...)
		if err != nil {
			Logf("%s: failed: %v", name, err)
		} else {
			Logf("%s: done", name)
		}
		return err
	}
}

// Run opens the log for the named program and runs f. A panic is written to the
// log, with its stack, before the program exits.
func Run(prog string, f func()) {
	Open(prog)
	defer func() {
		if r := recover(); r != nil {
			log.Printf("%s: panic: %v\n%s", prog, r, debug.Stack())
			os.Exit(2)
		}
	}()
	f()
}
