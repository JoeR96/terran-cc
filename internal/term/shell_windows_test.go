package term

import (
	"strings"
	"testing"
	"time"
)

// The shell runs commands, and Ctrl+C stops one even when this process was
// told to ignore Ctrl+C, as tccd is by the way it is started. After exit, a
// keypress starts it again.
func TestShellRunsAndStopsCommands(t *testing.T) {
	setConsoleCtrlHandler.Call(0, 1)
	shellArgs = `-NoLogo -NoProfile -NoExit -Command "Set-PSReadLineOption -HistorySaveStyle SaveNothing; 'shell ready'"`
	s := New("PowerShell", ShellStarter())
	defer s.Close()
	if err := s.Ensure(); err != nil {
		t.Fatal(err)
	}
	wait := func(want string) {
		t.Helper()
		for i := 0; i < 300; i++ {
			if strings.Contains(string(s.Scrollback()), want) {
				return
			}
			time.Sleep(50 * time.Millisecond)
		}
		t.Fatalf("no %q in %q", want, s.Scrollback())
	}
	wait("shell ready")
	s.Input([]byte("\"sum=$(40+2)\"\r"))
	wait("sum=42")
	s.Input([]byte("ping -t 127.0.0.1\r"))
	wait("TTL")
	s.Input([]byte("\x03"))
	wait("Control-C") // what is typed before this is thrown away
	s.Input([]byte("\"after=$(1+1)\"\r"))
	wait("after=2")

	s.Input([]byte("exit\r"))
	wait("[PowerShell exited.")
	if s.Running() {
		t.Fatal("still running after exit")
	}
	s.Input([]byte("\r"))
	for i := 0; i < 300 && strings.Count(string(s.Scrollback()), "shell ready") < 2; i++ {
		time.Sleep(50 * time.Millisecond)
	}
	s.Input([]byte("\"again=$(2+1)\"\r"))
	wait("again=3")
}
