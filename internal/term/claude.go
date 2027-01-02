package term

import (
	"bytes"
	"encoding/json"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"time"
)

// claudeMD tells the assistant session what it is for. Written once; Joe
// can edit it after.
const claudeMD = `# Terran CC assistant

You are the assistant inside Terran CC, Joe's command centre. This session
lives in the side widget and never ends, so keep answers short: say what
changed, with #ids.

## What you manage

Use the ` + "`tcc`" + ` CLI for everything (` + "`tcc --help`" + `, add ` + "`--json`" + ` to read output):

- Personal to-dos: ` + "`tcc todo \"title\" --when today|week|month --context irl|work|tech|osrs`" + `.
  Groups: irl is "Me", work, tech (things to learn or revise), osrs (Old School
  RuneScape goals; week = short term, month = medium, anytime = long).
- Sub to-dos: ` + "`tcc add \"title\" --parent <id>`" + `.
- Project tickets: ` + "`tcc add \"title\" --project <slug> [--inbox]`" + `; ` + "`tcc project ls`" + `.
  A new idea for a project goes to its inbox.
- Edit, finish, note: ` + "`tcc edit <id> ...`" + `, ` + "`tcc done <id>`" + `, ` + "`tcc note <id> \"text\"`" + `.
- Habits: ` + "`tcc habit`" + ` (shows each habit's unit and target), ` + "`tcc habit log water`" + `
  adds one step. When the list says 99-Strength, counters go up in ones.
- Timer: ` + "`tcc timer start --min 25 [--task \"...\"]`" + `, ` + "`tcc timer stop`" + `.

Look ids up with ` + "`tcc ls`" + ` or ` + "`tcc show <id>`" + ` before editing; never guess.
Only delete when Joe clearly says delete.

## OSRS

Joe plays Big Chopski, an ironman. Live data (daily runs, bank stock against
targets, skill targets) is at ` + "`GET http://127.0.0.1:47821/api/osrs`" + ` with the
bearer token from ` + "`%APPDATA%\\terran-cc\\daemon.json`" + ` (field ` + "`token`" + `).
Some OSRS to-dos tick themselves from the game data.

## Notes

Joe's older notes are his Obsidian vault in ` + "`%USERPROFILE%\\Documents\\Obsidian Vault`" + `.
Read them when useful; don't edit them unless he asks.
`

// settingsJSON lets the session run tcc without asking each time.
const settingsJSON = `{
  "permissions": {
    "allow": ["Bash(tcc:*)", "Bash(tcc *)"]
  }
}
`

// SetupDir creates the assistant's folder with its CLAUDE.md and settings,
// leaving any existing files alone.
func SetupDir(dir string) error {
	if err := os.MkdirAll(filepath.Join(dir, ".claude"), 0o755); err != nil {
		return err
	}
	for name, body := range map[string]string{
		"CLAUDE.md": claudeMD,
		filepath.Join(".claude", "settings.json"): settingsJSON,
	} {
		p := filepath.Join(dir, name)
		if _, err := os.Stat(p); err == nil {
			continue
		}
		if err := os.WriteFile(p, []byte(body), 0o644); err != nil {
			return err
		}
	}
	return nil
}

var nonWord = regexp.MustCompile(`[^A-Za-z0-9]`)

// lastConversation is the id of the newest Claude Code conversation in dir
// that was last used in a terminal, or "". Other Claude apps save theirs in
// the same place, so "claude --continue" could open one of those instead.
func lastConversation(dir string) string {
	home, err := os.UserHomeDir()
	if err != nil {
		return ""
	}
	abs, err := filepath.Abs(dir)
	if err != nil {
		return ""
	}
	files, _ := filepath.Glob(filepath.Join(home, ".claude", "projects", nonWord.ReplaceAllString(abs, "-"), "*.jsonl"))
	return newestTerminal(files)
}

func newestTerminal(files []string) string {
	id, when := "", time.Time{}
	for _, f := range files {
		st, err := os.Stat(f)
		if err != nil || !st.ModTime().After(when) || lastEntrypoint(f, st.Size()) != "cli" {
			continue
		}
		id, when = strings.TrimSuffix(filepath.Base(f), ".jsonl"), st.ModTime()
	}
	return id
}

// lastEntrypoint is the kind of app that last wrote to a transcript: "cli"
// is a terminal. Only the end is read, as transcripts can be large.
func lastEntrypoint(path string, size int64) string {
	f, err := os.Open(path)
	if err != nil {
		return ""
	}
	defer f.Close()
	const tail = 1 << 20
	if size > tail {
		f.Seek(-tail, io.SeekEnd)
	}
	b, _ := io.ReadAll(f)
	lines := bytes.Split(b, []byte("\n"))
	for i := len(lines) - 1; i >= 0; i-- {
		var l struct {
			Entrypoint string `json:"entrypoint"`
		}
		if json.Unmarshal(lines[i], &l) == nil && l.Entrypoint != "" {
			return l.Entrypoint
		}
	}
	return ""
}

// cleanEnv is the environment for the session's claude: tccd's own, minus
// any Claude Code session markers it inherited (a claude started inside
// another session turns transcript saving off, which breaks --continue),
// plus a colour terminal.
func cleanEnv(env []string) []string {
	var out []string
	for _, kv := range env {
		k, _, _ := strings.Cut(kv, "=")
		if strings.EqualFold(k, "CLAUDECODE") || strings.HasPrefix(strings.ToUpper(k), "CLAUDE_CODE_") {
			continue
		}
		out = append(out, kv)
	}
	return append(out, "TERM=xterm-256color", "COLORTERM=truecolor")
}
