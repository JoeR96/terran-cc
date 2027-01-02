// Package term keeps long-lived terminal programs (Claude Code, a shell)
// running for the side widget, one in each Session: it holds the process, its scrollback and every
// connected viewer, so closing a window never ends the session.
package term

import (
	"context"
	"io"
	"sync"
	"time"
)

// Proc is a program attached to a pseudo-terminal.
type Proc interface {
	io.ReadWriter
	Resize(cols, rows int) error
	Wait(ctx context.Context) (uint32, error)
	Close() error
}

// Starter launches the program. again is true when it is being restarted
// after exiting, so it should pick up where it left off.
type Starter func(cols, rows int, again bool) (Proc, error)

const maxScrollback = 512 << 10

// Session is the one running program plus what it has printed.
type Session struct {
	name  string
	start Starter

	mu      sync.Mutex
	proc    Proc
	started bool // has run at least once
	cols    int
	rows    int
	buf     []byte
	subs    map[chan []byte]struct{}
	closed  bool
}

// New makes a session. name is what it is called when it exits: "Claude".
func New(name string, start Starter) *Session {
	return &Session{name: name, start: start, cols: 100, rows: 30, subs: map[chan []byte]struct{}{}}
}

// Ensure starts the program if it isn't running.
func (s *Session) Ensure() error {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.ensureLocked()
}

func (s *Session) ensureLocked() error {
	if s.proc != nil || s.closed {
		return nil
	}
	p, err := s.start(s.cols, s.rows, s.started)
	if err != nil {
		return err
	}
	s.proc, s.started = p, true
	go s.pump(p)
	return nil
}

// pump copies the program's output to the scrollback and the viewers.
func (s *Session) pump(p Proc) {
	go s.watch(p)
	b := make([]byte, 32<<10)
	for {
		n, err := p.Read(b)
		if n > 0 {
			s.append(append([]byte(nil), b[:n]...))
		}
		if err != nil {
			return
		}
	}
}

// lastWords is how long an exited program's final output gets to arrive.
const lastWords = 100 * time.Millisecond

// watch notices when the program exits. Windows keeps a pseudo-terminal's
// output open after that, so reading it never ends until it is closed here.
func (s *Session) watch(p Proc) {
	p.Wait(context.Background())
	time.Sleep(lastWords)
	s.mu.Lock()
	ours := s.takeLocked(p)
	if ours {
		s.appendLocked([]byte("\r\n\x1b[33m[" + s.name + " exited. Press any key to start it again.]\x1b[0m\r\n"))
	}
	s.mu.Unlock()
	if ours {
		p.Close()
	}
}

// takeLocked drops p as the running program. Only the caller that gets true
// closes it, so it is closed once.
func (s *Session) takeLocked(p Proc) bool {
	if p == nil || s.proc != p {
		return false
	}
	s.proc = nil
	return true
}

func (s *Session) append(b []byte) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.appendLocked(b)
}

func (s *Session) appendLocked(b []byte) {
	s.buf = append(s.buf, b...)
	if over := len(s.buf) - maxScrollback; over > 0 {
		s.buf = append([]byte(nil), s.buf[over:]...)
	}
	for ch := range s.subs {
		select {
		case ch <- b:
		default: // a stalled viewer misses output rather than stalling the program
		}
	}
}

// Running reports whether the program is up.
func (s *Session) Running() bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.proc != nil
}

// Scrollback is everything printed so far, up to the cap.
func (s *Session) Scrollback() []byte {
	s.mu.Lock()
	defer s.mu.Unlock()
	return append([]byte(nil), s.buf...)
}

// Subscribe returns live output and a func to stop it.
func (s *Session) Subscribe() (<-chan []byte, func()) {
	ch := make(chan []byte, 256)
	s.mu.Lock()
	s.subs[ch] = struct{}{}
	s.mu.Unlock()
	return ch, func() {
		s.mu.Lock()
		delete(s.subs, ch)
		s.mu.Unlock()
	}
}

// Input types into the program. With the program stopped, a keypress
// starts it again instead.
func (s *Session) Input(b []byte) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.proc == nil {
		return s.ensureLocked()
	}
	_, err := s.proc.Write(b)
	return err
}

// Resize sets the terminal size; the most recent viewer's size wins.
func (s *Session) Resize(cols, rows int) {
	if cols < 20 || rows < 5 {
		return
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	s.cols, s.rows = cols, rows
	if s.proc != nil {
		s.proc.Resize(cols, rows)
	}
}

// Close ends the program for good (tccd shutting down).
func (s *Session) Close() {
	s.mu.Lock()
	s.closed = true
	p := s.proc
	ours := s.takeLocked(p)
	s.mu.Unlock()
	if ours {
		p.Close()
	}
}
