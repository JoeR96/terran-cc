package term

import (
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestNewestTerminalConversation(t *testing.T) {
	dir := t.TempDir()
	var files []string
	add := func(id, body string, age time.Duration) {
		p := filepath.Join(dir, id+".jsonl")
		if err := os.WriteFile(p, []byte(body), 0o600); err != nil {
			t.Fatal(err)
		}
		at := time.Now().Add(-age)
		os.Chtimes(p, at, at)
		files = append(files, p)
	}
	if got := newestTerminal(nil); got != "" {
		t.Fatalf("no conversations: %q", got)
	}
	add("app", `{"type":"user","entrypoint":"claude-desktop"}`+"\n", time.Minute)
	if got := newestTerminal(files); got != "" {
		t.Fatalf("only another app's: %q", got)
	}
	add("old", `{"type":"user","entrypoint":"cli"}`+"\n", 3*time.Hour)
	// Started in another app, then carried on in the terminal. What is said
	// in it doesn't count, and nor do lines that name no app.
	add("mine", `{"entrypoint":"claude-desktop"}`+"\n"+`{"entrypoint":"cli","message":"\"entrypoint\":\"claude-desktop\""}`+"\n"+`{"type":"summary"}`+"\n", time.Hour)
	// Started in the terminal, then taken over by another app.
	add("taken", `{"entrypoint":"cli"}`+"\n"+`{"entrypoint":"claude-desktop"}`+"\n", time.Second)
	if got := newestTerminal(files); got != "mine" {
		t.Fatalf("got %q", got)
	}
}
