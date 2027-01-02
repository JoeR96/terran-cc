package api

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"terrancc/internal/core"
	"terrancc/internal/events"
	"terrancc/internal/model"
	"terrancc/internal/osrs"
	"terrancc/internal/store/sqlite"
	"terrancc/internal/term"
	"terrancc/internal/timer"

	"github.com/coder/websocket"
)

const tok = "secret"

type env struct {
	srv  *httptest.Server
	svc  *core.Service
	home string
}

func setup(t *testing.T) *env { return setupWith(t) }

func setupWith(t *testing.T, opts ...Option) *env {
	t.Helper()
	home := t.TempDir()
	db, err := sqlite.Open(filepath.Join(home, "t.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { db.Close() })
	svc := &core.Service{Store: db, Clock: core.SystemClock{}}
	if err := svc.SeedHabits(context.Background()); err != nil {
		t.Fatal(err)
	}
	h := New(svc, timer.New(timer.DefaultConfig(), time.Now), events.NewBus(), tok, home, opts...)
	srv := httptest.NewServer(h)
	t.Cleanup(srv.Close)
	return &env{srv: srv, svc: svc, home: home}
}

func (e *env) do(t *testing.T, method, path string, body any, out any) int {
	t.Helper()
	var r io.Reader
	if body != nil {
		b, _ := json.Marshal(body)
		r = bytes.NewReader(b)
	}
	req, _ := http.NewRequest(method, e.srv.URL+path, r)
	req.Header.Set("Authorization", "Bearer "+tok)
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	if out != nil {
		json.NewDecoder(resp.Body).Decode(out)
	}
	return resp.StatusCode
}

func TestHealthNoAuth(t *testing.T) {
	e := setup(t)
	resp, err := http.Get(e.srv.URL + "/api/health")
	if err != nil || resp.StatusCode != 200 {
		t.Fatalf("%v %v", resp, err)
	}
	var m map[string]any
	json.NewDecoder(resp.Body).Decode(&m)
	if m["ok"] != true || m["version"] == "" {
		t.Fatalf("%v", m)
	}
}

func TestAuthRequired(t *testing.T) {
	e := setup(t)
	resp, _ := http.Get(e.srv.URL + "/api/items")
	if resp.StatusCode != 401 {
		t.Fatalf("got %d", resp.StatusCode)
	}
	req, _ := http.NewRequest("GET", e.srv.URL+"/api/items", nil)
	req.Header.Set("Authorization", "Bearer wrong")
	resp, _ = http.DefaultClient.Do(req)
	if resp.StatusCode != 401 {
		t.Fatalf("wrong token got %d", resp.StatusCode)
	}
}

func TestItemLifecycleHTTP(t *testing.T) {
	e := setup(t)
	var p model.Project
	if c := e.do(t, "POST", "/api/projects", map[string]any{"name": "BDTV Bonanza", "repo_path": `C:\repo`}, &p); c != 201 {
		t.Fatalf("project %d", c)
	}
	var it model.Item
	if c := e.do(t, "POST", "/api/items", map[string]any{"title": "Fix bot melee", "project_id": p.ID, "kind": "bug"}, &it); c != 201 {
		t.Fatalf("item %d", c)
	}
	path := "/api/items/" + itoa(it.ID)
	e.do(t, "POST", path+"/start", map[string]any{"branch": "fix/melee", "session": "bdb-t2"}, &it)
	if it.Status != model.StatusInProgress || it.Branch != "fix/melee" {
		t.Fatalf("start %+v", it)
	}
	e.do(t, "POST", path+"/note", map[string]any{"text": "bots swing guns"}, &it)
	e.do(t, "POST", path+"/evidence", map[string]any{"evidence": []map[string]string{{"type": "commit", "value": "abc123"}}}, &it)
	e.do(t, "POST", path+"/review", nil, &it)
	var got model.Item
	e.do(t, "GET", path, nil, &got)
	if got.Status != model.StatusReview || len(got.Evidence) != 1 || !strings.Contains(got.Notes, "bots swing guns") {
		t.Fatalf("final %+v", got)
	}
	var list []model.Item
	e.do(t, "GET", "/api/items?project=bdtv-bonanza&status=review,done", nil, &list)
	if len(list) != 1 {
		t.Fatalf("list %d", len(list))
	}
	if c := e.do(t, "DELETE", path, nil, nil); c != 204 {
		t.Fatalf("delete %d", c)
	}
}

func TestPatchItem(t *testing.T) {
	e := setup(t)
	var p model.Project
	e.do(t, "POST", "/api/projects", map[string]any{"name": "P"}, &p)
	var it model.Item
	e.do(t, "POST", "/api/items", map[string]any{"title": "todo"}, &it)
	path := "/api/items/" + itoa(it.ID)
	e.do(t, "PATCH", path, map[string]any{"project_id": "p", "when": "today", "model": "Opus 5.5"}, &it)
	if it.ProjectID == nil || *it.ProjectID != p.ID || it.Kind != model.KindTask || it.When != model.WhenToday || it.Model != "Opus 5.5" {
		t.Fatalf("patch %+v", it)
	}
	e.do(t, "PATCH", path, map[string]any{"project_id": nil}, &it)
	if it.ProjectID != nil {
		t.Fatalf("clear project %+v", it)
	}
}

func TestProjectBySlug(t *testing.T) {
	e := setup(t)
	e.do(t, "POST", "/api/projects", map[string]any{"name": "BDTV Bonanza"}, nil)
	var p model.Project
	if c := e.do(t, "GET", "/api/projects/bdtv-bonanza", nil, &p); c != 200 || p.Name != "BDTV Bonanza" {
		t.Fatalf("%d %+v", c, p)
	}
	e.do(t, "PATCH", "/api/projects/bdtv-bonanza", map[string]any{"repo_path": `D:\x`}, &p)
	if p.RepoPath != `D:\x` {
		t.Fatalf("%+v", p)
	}
	if c := e.do(t, "POST", "/api/projects", map[string]any{"name": "BDTV Bonanza"}, nil); c != 409 {
		t.Fatalf("dup %d", c)
	}
}

func TestErrorMapping(t *testing.T) {
	e := setup(t)
	var m map[string]string
	if c := e.do(t, "GET", "/api/items/999", nil, &m); c != 404 || !strings.Contains(m["error"], "#999") {
		t.Fatalf("%d %v", c, m)
	}
	if c := e.do(t, "POST", "/api/items", map[string]any{"title": "x", "when": "tomorrow"}, &m); c != 400 || !strings.Contains(m["error"], "when") {
		t.Fatalf("%d %v", c, m)
	}
	if c := e.do(t, "GET", "/api/items/abc", nil, &m); c != 400 {
		t.Fatalf("bad id %d", c)
	}
	if c := e.do(t, "POST", "/api/items", "not an object", &m); c != 400 {
		t.Fatalf("bad json %d", c)
	}
	if c := e.do(t, "GET", "/api/items?project=nope", nil, &m); c != 404 {
		t.Fatalf("unknown project %d", c)
	}
}

func TestHabitLogHTTP(t *testing.T) {
	e := setup(t)
	var d model.HabitDay
	if c := e.do(t, "POST", "/api/habits/water/log", map[string]any{}, &d); c != 200 || d.Value != 250 {
		t.Fatalf("%d %+v", c, d)
	}
	e.do(t, "POST", "/api/habits/water/log", map[string]any{"delta": 500}, &d)
	if d.Value != 750 {
		t.Fatalf("%+v", d)
	}
	var day struct {
		Date   string           `json:"date"`
		Streak int              `json:"streak"`
		Habits []model.HabitDay `json:"habits"`
	}
	e.do(t, "GET", "/api/habits", nil, &day)
	if len(day.Habits) != 5 || day.Habits[1].Value != 750 || day.Date == "" {
		t.Fatalf("%+v", day)
	}
	var m map[string]string
	if c := e.do(t, "POST", "/api/habits/wa/log", map[string]any{}, &m); c != 400 || !strings.Contains(m["error"], "ambiguous") {
		t.Fatalf("%d %v", c, m)
	}
}

func TestTimerToggleHTTP(t *testing.T) {
	e := setup(t)
	var s map[string]any
	e.do(t, "POST", "/api/timer/toggle", nil, &s)
	if s["state"] != "running" {
		t.Fatalf("%v", s)
	}
	e.do(t, "PUT", "/api/timer/config", map[string]any{"focus_min": 50, "short_min": 10, "long_min": 20, "long_every": 4}, &s)
	e.do(t, "POST", "/api/timer/stop", nil, &s)
	if s["remaining_s"] != float64(3000) {
		t.Fatalf("config not applied: %v", s)
	}
	v, ok, _ := e.svc.Store.GetSetting(context.Background(), "timer.config")
	if !ok || !strings.Contains(v, `"focus_min":50`) {
		t.Fatalf("config not persisted: %q", v)
	}
}

func TestTimerCountdownHTTP(t *testing.T) {
	e := setup(t)
	var s map[string]any
	e.do(t, "POST", "/api/timer/start", map[string]any{"minutes": 10, "label": " Get inquisitor mace "}, &s)
	if s["state"] != "running" || s["total_s"] != float64(600) || s["remaining_s"] != float64(600) || s["label"] != "Get inquisitor mace" {
		t.Fatalf("%v", s)
	}
	for _, m := range []float64{-1, 0.0001, 24 * 60} {
		if c := e.do(t, "POST", "/api/timer/start", map[string]any{"minutes": m}, nil); c != 400 {
			t.Errorf("minutes %v: got %d, want 400", m, c)
		}
	}
}

func TestAddItemByProjectSlug(t *testing.T) {
	e := setup(t)
	e.do(t, "POST", "/api/projects", map[string]any{"name": "Big Dave's Bonanza", "slug": "bdb"}, nil)
	var made model.Item
	if c := e.do(t, "POST", "/api/items", map[string]any{"title": "Exploding barrels", "project_id": "bdb", "inbox": true}, &made); c != 201 || made.ProjectID == nil {
		t.Fatalf("add by project slug: %d %+v", c, made)
	}
}

func TestOSRSRoutes(t *testing.T) {
	icons := 0
	wiki := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		icons++
		if r.URL.Path != "/images/Anglerfish.png" {
			http.NotFound(w, r)
			return
		}
		w.Header().Set("Content-Type", "image/png")
		w.Write([]byte("PNG"))
	}))
	defer wiki.Close()
	cfg := osrs.DefaultConfig()
	cfg.RuneLite = t.TempDir()
	o := osrs.NewService(cfg)
	e := setupWith(t, WithOSRS(o, wiki.URL+"/images/"))

	var st osrs.Status
	if c := e.do(t, "GET", "/api/osrs", nil, &st); c != 200 || st.Account != "big chopski" || len(st.Runs) != 7 || len(st.Stock) == 0 {
		t.Fatalf("%d %+v", c, st)
	}
	var got osrs.Config
	cfg2 := o.Config()
	cfg2.Stock = cfg2.Stock[:1]
	cfg2.Stock[0].Target = 123
	if c := e.do(t, "PUT", "/api/osrs/config", cfg2, &got); c != 200 || len(got.Stock) != 1 || got.Stock[0].Target != 123 {
		t.Fatalf("put %d %+v", c, got)
	}
	if v, ok, _ := e.svc.Store.GetSetting(context.Background(), "osrs.config"); !ok || !strings.Contains(v, `"target":123`) {
		t.Fatalf("config not saved: %q", v)
	}

	// Icons load with ?token= (they're <img> tags) and are fetched once.
	for range 2 {
		resp, err := http.Get(e.srv.URL + "/api/osrs/icon/Anglerfish.png?token=" + tok)
		if err != nil || resp.StatusCode != 200 {
			t.Fatalf("icon %v %v", resp, err)
		}
		b, _ := io.ReadAll(resp.Body)
		resp.Body.Close()
		if string(b) != "PNG" {
			t.Fatalf("icon body %q", b)
		}
	}
	if icons != 1 {
		t.Fatalf("wiki asked %d times", icons)
	}
	if c := e.do(t, "GET", "/api/osrs/icon/..%2Fsecret.png", nil, nil); c != 400 {
		t.Fatalf("bad name: %d", c)
	}
}

func TestOSRSTicksMaterialsFromTheBank(t *testing.T) {
	dir := t.TempDir()
	os.MkdirAll(filepath.Join(dir, "Data Exports"), 0o755)
	os.WriteFile(filepath.Join(dir, "Data Exports", "container_bank.json"), []byte(`{"id":4823,"quantity":900,"name":"Adamantite nails"}`+"\n"+`{"id":1,"quantity":3,"name":"Camphor plank"}`+"\n"), 0o644)
	cfg := osrs.DefaultConfig()
	cfg.RuneLite = dir
	o := osrs.NewService(cfg)
	e := setupWith(t, WithOSRS(o, ""))
	var boat, nails, planks model.Item
	e.do(t, "POST", "/api/items", map[string]any{"title": "Great white shark boat", "context": "osrs", "when": "week"}, &boat)
	e.do(t, "POST", "/api/items", map[string]any{"title": "716 adamantite nails", "parent_id": boat.ID}, &nails)
	e.do(t, "POST", "/api/items", map[string]any{"title": "26 camphor planks", "parent_id": boat.ID}, &planks)

	o.Poll() // reads the bank and syncs the goals
	var got model.Item
	e.do(t, "GET", fmt.Sprintf("/api/items/%d", nails.ID), nil, &got)
	if got.Status != model.StatusDone || !strings.Contains(got.Notes, "900 in the bank") {
		t.Fatalf("nails %+v", got)
	}
	e.do(t, "GET", fmt.Sprintf("/api/items/%d", planks.ID), nil, &got)
	if got.Status == model.StatusDone {
		t.Fatal("3 of 26 planks is not done")
	}
	var st struct {
		Pieces map[string]osrs.Piece `json:"pieces"`
	}
	e.do(t, "GET", "/api/osrs", nil, &st)
	if p := st.Pieces[fmt.Sprint(planks.ID)]; p != (osrs.Piece{Have: 3, Need: 26}) {
		t.Fatalf("pieces %+v", st.Pieces)
	}
}

// pipeProc is a terminal program for the websocket test: it echoes input.
type pipeProc struct {
	r *io.PipeReader
	w *io.PipeWriter
}

func (p *pipeProc) Read(b []byte) (int, error)           { return p.r.Read(b) }
func (p *pipeProc) Write(b []byte) (int, error)          { return p.w.Write(append([]byte("echo:"), b...)) }
func (p *pipeProc) Resize(int, int) error                { return nil }
func (p *pipeProc) Wait(context.Context) (uint32, error) { select {} }
func (p *pipeProc) Close() error                         { return p.w.Close() }

func TestTerminalWebsockets(t *testing.T) {
	sess := func(name string) *term.Session {
		return term.New(name, func(cols, rows int, again bool) (term.Proc, error) {
			r, w := io.Pipe()
			go w.Write([]byte("Welcome to " + name + "\r\n"))
			return &pipeProc{r, w}, nil
		})
	}
	e := setupWith(t, WithTerminal(sess("Claude Code")), WithShell(sess("PowerShell")))
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	for path, name := range map[string]string{"/api/term": "Claude Code", "/api/term/shell": "PowerShell"} {
		url := "ws" + strings.TrimPrefix(e.srv.URL, "http") + path
		if _, _, err := websocket.Dial(ctx, url, nil); err == nil {
			t.Fatalf("%s: no token should be refused", path)
		}
		if _, _, err := websocket.Dial(ctx, url+"?token=wrong", nil); err == nil {
			t.Fatalf("%s: a wrong token should be refused", path)
		}
		c, _, err := websocket.Dial(ctx, url+"?token="+tok, nil)
		if err != nil {
			t.Fatal(err)
		}
		defer c.CloseNow()
		read := func(want string) {
			t.Helper()
			var got string
			for !strings.Contains(got, want) {
				_, b, err := c.Read(ctx)
				if err != nil {
					t.Fatalf("waiting for %q, got %q: %v", want, got, err)
				}
				got += string(b)
			}
		}
		read("Welcome to " + name)
		c.Write(ctx, websocket.MessageText, []byte(`{"t":"i","d":"hi"}`))
		read("echo:hi")
		c.Write(ctx, websocket.MessageText, []byte(`{"t":"r","c":120,"r":40}`))
	}
}

func TestVaultSearchAndRead(t *testing.T) {
	vault := t.TempDir()
	os.MkdirAll(filepath.Join(vault, "Hobbies", "OSRS"), 0o755)
	os.WriteFile(filepath.Join(vault, "Hobbies", "OSRS", "goals.md"), []byte("## Goals\n\tVoidwaker\n\tMasori\n"), 0o644)
	os.WriteFile(filepath.Join(vault, "Home.md"), []byte("nothing here"), 0o644)
	os.WriteFile(filepath.Join(filepath.Dir(vault), "secret.md"), []byte("voidwaker"), 0o644)
	e := setupWith(t, WithVault(vault))

	var hits []map[string]any
	if c := e.do(t, "GET", "/api/vault/search?q=voidwaker", nil, &hits); c != 200 || len(hits) != 1 || hits[0]["path"] != "Hobbies/OSRS/goals.md" {
		t.Fatalf("search %d %v", c, hits)
	}
	var note map[string]string
	if c := e.do(t, "GET", "/api/vault/note?path=Hobbies/OSRS/goals.md", nil, &note); c != 200 || !strings.Contains(note["text"], "Masori") {
		t.Fatalf("read %d %v", c, note)
	}
	for _, bad := range []string{"../secret.md", "..%2Fsecret.md", "C:/Windows/win.ini", "Hobbies/../../secret.md"} {
		if c := e.do(t, "GET", "/api/vault/note?path="+bad, nil, nil); c != 400 && c != 404 {
			t.Errorf("%s: %d", bad, c)
		}
	}
}

func TestVaultTreeListsFilesAndSkipsHidden(t *testing.T) {
	vault := t.TempDir()
	os.MkdirAll(filepath.Join(vault, "Hobbies", "OSRS"), 0o755)
	os.MkdirAll(filepath.Join(vault, ".obsidian"), 0o755)
	os.WriteFile(filepath.Join(vault, "Hobbies", "OSRS", "goals.md"), []byte("x"), 0o644)
	os.WriteFile(filepath.Join(vault, ".obsidian", "app.json"), []byte("{}"), 0o644)
	os.WriteFile(filepath.Join(vault, "shot.png"), []byte("png"), 0o644)
	e := setupWith(t, WithVault(vault))

	var entries []map[string]any
	if c := e.do(t, "GET", "/api/vault/tree", nil, &entries); c != 200 {
		t.Fatalf("tree %d", c)
	}
	got := map[string]bool{}
	for _, en := range entries {
		got[en["path"].(string)] = en["dir"].(bool)
	}
	if got["Hobbies"] != true || got["Hobbies/OSRS"] != true || got["Hobbies/OSRS/goals.md"] != false || got["shot.png"] != false {
		t.Fatalf("entries %v", got)
	}
	if _, hidden := got[".obsidian"]; hidden {
		t.Fatal("tree listed .obsidian")
	}
	if _, hidden := got[".obsidian/app.json"]; hidden {
		t.Fatal("tree listed a hidden file")
	}
}

func TestVaultWriteNote(t *testing.T) {
	vault := t.TempDir()
	os.MkdirAll(filepath.Join(vault, "Hobbies"), 0o755)
	os.WriteFile(filepath.Join(vault, "Hobbies", "goals.md"), []byte("old"), 0o644)
	os.WriteFile(filepath.Join(filepath.Dir(vault), "secret.md"), []byte("nope"), 0o644)
	e := setupWith(t, WithVault(vault))

	if c := e.do(t, "PUT", "/api/vault/note?path=Hobbies/goals.md", map[string]string{"text": "new line"}, nil); c != 200 {
		t.Fatalf("write %d", c)
	}
	b, err := os.ReadFile(filepath.Join(vault, "Hobbies", "goals.md"))
	if err != nil || string(b) != "new line" {
		t.Fatalf("file %q %v", b, err)
	}
	var note map[string]string
	if c := e.do(t, "GET", "/api/vault/note?path=Hobbies/goals.md", nil, &note); c != 200 || note["text"] != "new line" {
		t.Fatalf("read back %d %v", c, note)
	}
	for _, bad := range []string{"../secret.md", "Hobbies/../../secret.md", "Hobbies/pic.png", "Missing/new.md"} {
		if c := e.do(t, "PUT", "/api/vault/note?path="+bad, map[string]string{"text": "x"}, nil); c != 400 {
			t.Errorf("%s: %d, want 400", bad, c)
		}
	}
	secret, _ := os.ReadFile(filepath.Join(filepath.Dir(vault), "secret.md"))
	if string(secret) != "nope" {
		t.Fatalf("wrote outside the vault: %q", secret)
	}
}

func TestVaultCreateNoteAndFolder(t *testing.T) {
	vault := t.TempDir()
	os.WriteFile(filepath.Join(vault, "Home.md"), []byte("keep"), 0o644)
	e := setupWith(t, WithVault(vault))

	if c := e.do(t, "POST", "/api/vault/dir?path=Ideas", nil, nil); c != 200 {
		t.Fatalf("mkdir %d", c)
	}
	if c := e.do(t, "POST", "/api/vault/note?path=Ideas/new.md", nil, nil); c != 200 {
		t.Fatalf("create %d", c)
	}
	if b, err := os.ReadFile(filepath.Join(vault, "Ideas", "new.md")); err != nil || len(b) != 0 {
		t.Fatalf("new note %q %v", b, err)
	}
	if c := e.do(t, "POST", "/api/vault/note?path=Home.md", nil, nil); c != 409 {
		t.Fatalf("create over a note: %d, want 409", c)
	}
	if b, _ := os.ReadFile(filepath.Join(vault, "Home.md")); string(b) != "keep" {
		t.Fatalf("existing note changed: %q", b)
	}
	if c := e.do(t, "POST", "/api/vault/dir?path=Ideas", nil, nil); c != 409 {
		t.Fatalf("mkdir twice: %d, want 409", c)
	}
	for _, bad := range []string{"../out.md", "Missing/new.md", "pic.png", ".obsidian/x.md", ".trash/x.md"} {
		if c := e.do(t, "POST", "/api/vault/note?path="+bad, nil, nil); c != 400 {
			t.Errorf("note %s: %d, want 400", bad, c)
		}
	}
	for _, bad := range []string{"../out", ".obsidian/x", "Missing/deep"} {
		if c := e.do(t, "POST", "/api/vault/dir?path="+bad, nil, nil); c != 400 {
			t.Errorf("dir %s: %d, want 400", bad, c)
		}
	}
}

func TestVaultMove(t *testing.T) {
	vault := t.TempDir()
	os.MkdirAll(filepath.Join(vault, "A"), 0o755)
	os.MkdirAll(filepath.Join(vault, "B"), 0o755)
	os.WriteFile(filepath.Join(vault, "A", "one.md"), []byte("1"), 0o644)
	os.WriteFile(filepath.Join(vault, "two.md"), []byte("2"), 0o644)
	e := setupWith(t, WithVault(vault))

	mv := func(from, to string) int {
		return e.do(t, "POST", "/api/vault/move", map[string]string{"from": from, "to": to}, nil)
	}
	if c := mv("A/one.md", "B/uno.md"); c != 200 {
		t.Fatalf("move %d", c)
	}
	if b, err := os.ReadFile(filepath.Join(vault, "B", "uno.md")); err != nil || string(b) != "1" {
		t.Fatalf("moved note %q %v", b, err)
	}
	if c := mv("B/uno.md", "two.md"); c != 409 {
		t.Fatalf("move over a note: %d, want 409", c)
	}
	if c := mv("two.md", "Two.md"); c != 200 {
		t.Fatalf("case-only rename %d", c)
	}
	if c := mv("B", "C"); c != 200 {
		t.Fatalf("rename folder %d", c)
	}
	if _, err := os.Stat(filepath.Join(vault, "C", "uno.md")); err != nil {
		t.Fatalf("folder not renamed: %v", err)
	}
	for _, p := range [][2]string{{"C", "C/inner"}, {"Two.md", "../out.md"}, {"nope.md", "x.md"}, {"Two.md", ".trash/Two.md"}, {"Two.md", "two.txt"}} {
		if c := mv(p[0], p[1]); c != 400 && c != 404 {
			t.Errorf("%s -> %s: %d, want 400/404", p[0], p[1], c)
		}
	}
}

func TestVaultDeleteMovesToTrash(t *testing.T) {
	vault := t.TempDir()
	os.MkdirAll(filepath.Join(vault, "A"), 0o755)
	os.WriteFile(filepath.Join(vault, "A", "one.md"), []byte("1"), 0o644)
	os.WriteFile(filepath.Join(vault, "one.md"), []byte("root"), 0o644)
	e := setupWith(t, WithVault(vault))

	if c := e.do(t, "DELETE", "/api/vault/entry?path=A/one.md", nil, nil); c != 200 {
		t.Fatalf("delete %d", c)
	}
	if c := e.do(t, "DELETE", "/api/vault/entry?path=one.md", nil, nil); c != 200 {
		t.Fatalf("delete second %d", c)
	}
	if b, err := os.ReadFile(filepath.Join(vault, ".trash", "one.md")); err != nil || string(b) != "1" {
		t.Fatalf("first in trash %q %v", b, err)
	}
	if b, err := os.ReadFile(filepath.Join(vault, ".trash", "one 1.md")); err != nil || string(b) != "root" {
		t.Fatalf("second in trash %q %v", b, err)
	}
	if c := e.do(t, "DELETE", "/api/vault/entry?path=A", nil, nil); c != 200 {
		t.Fatalf("delete folder %d", c)
	}
	if _, err := os.Stat(filepath.Join(vault, ".trash", "A")); err != nil {
		t.Fatalf("folder not in trash: %v", err)
	}
	for _, bad := range []string{"../x", ".trash/one.md", ".obsidian"} {
		if c := e.do(t, "DELETE", "/api/vault/entry?path="+bad, nil, nil); c != 400 {
			t.Errorf("%s: %d, want 400", bad, c)
		}
	}
	if c := e.do(t, "DELETE", "/api/vault/entry?path=gone.md", nil, nil); c != 404 {
		t.Errorf("missing: %d, want 404", c)
	}
}

func TestVaultFileServesImages(t *testing.T) {
	vault := t.TempDir()
	os.MkdirAll(filepath.Join(vault, "Hobbies"), 0o755)
	os.WriteFile(filepath.Join(vault, "Hobbies", "shot.png"), []byte("png-bytes"), 0o644)
	os.WriteFile(filepath.Join(vault, "Hobbies", "goals.md"), []byte("note"), 0o644)
	os.WriteFile(filepath.Join(filepath.Dir(vault), "secret.png"), []byte("nope"), 0o644)
	e := setupWith(t, WithVault(vault))

	resp, err := http.Get(e.srv.URL + "/api/vault/file?path=Hobbies/shot.png&token=" + tok)
	if err != nil {
		t.Fatal(err)
	}
	b, _ := io.ReadAll(resp.Body)
	resp.Body.Close()
	if resp.StatusCode != 200 || string(b) != "png-bytes" || !strings.HasPrefix(resp.Header.Get("Content-Type"), "image/png") {
		t.Fatalf("file %d %q %q", resp.StatusCode, b, resp.Header.Get("Content-Type"))
	}
	resp, _ = http.Get(e.srv.URL + "/api/vault/file?path=Hobbies/shot.png&token=wrong")
	resp.Body.Close()
	if resp.StatusCode != 401 {
		t.Fatalf("wrong token: %d", resp.StatusCode)
	}
	for _, bad := range []string{"../secret.png", "Hobbies/../../secret.png", "Hobbies/goals.md"} {
		if c := e.do(t, "GET", "/api/vault/file?path="+bad, nil, nil); c != 400 {
			t.Errorf("%s: %d, want 400", bad, c)
		}
	}
}

func TestVaultNoteFullRead(t *testing.T) {
	vault := t.TempDir()
	body := strings.Repeat("a", maxNoteBytes+1)
	os.WriteFile(filepath.Join(vault, "long.md"), []byte(body), 0o644)
	e := setupWith(t, WithVault(vault))

	var note map[string]string
	if c := e.do(t, "GET", "/api/vault/note?path=long.md", nil, &note); c != 200 || len(note["text"]) != maxNoteBytes {
		t.Fatalf("capped read %d len %d", c, len(note["text"]))
	}
	if c := e.do(t, "GET", "/api/vault/note?path=long.md&full=1", nil, &note); c != 200 || note["text"] != body {
		t.Fatalf("full read %d len %d", c, len(note["text"]))
	}
}

func upload(t *testing.T, e *env, id int64, name, body string) model.Item {
	t.Helper()
	var buf bytes.Buffer
	mw := multipart.NewWriter(&buf)
	fw, _ := mw.CreateFormFile("file", name)
	fw.Write([]byte(body))
	mw.Close()
	req, _ := http.NewRequest("POST", e.srv.URL+"/api/items/"+itoa(id)+"/attachments", &buf)
	req.Header.Set("Authorization", "Bearer "+tok)
	req.Header.Set("Content-Type", mw.FormDataContentType())
	resp, err := http.DefaultClient.Do(req)
	if err != nil || resp.StatusCode != 200 {
		t.Fatalf("upload: %v %v", resp.StatusCode, err)
	}
	var it model.Item
	json.NewDecoder(resp.Body).Decode(&it)
	return it
}

func TestAttachment(t *testing.T) {
	e := setup(t)
	var it model.Item
	e.do(t, "POST", "/api/items", map[string]any{"title": "x"}, &it)
	it = upload(t, e, it.ID, `..\..\shot.png`, "png1")
	it = upload(t, e, it.ID, "shot.png", "png2")
	want := []string{"attachments/1/shot.png", "attachments/1/shot-1.png"}
	if len(it.Attachments) != 2 || it.Attachments[0] != want[0] || it.Attachments[1] != want[1] {
		t.Fatalf("%v want %v", it.Attachments, want)
	}
	if b, _ := os.ReadFile(filepath.Join(e.home, "attachments", "1", "shot.png")); string(b) != "png1" {
		t.Fatalf("file %q", b)
	}
	req, _ := http.NewRequest("GET", e.srv.URL+"/api/items/1/attachments/shot-1.png", nil)
	req.Header.Set("Authorization", "Bearer "+tok)
	resp, err := http.DefaultClient.Do(req)
	if err != nil || resp.StatusCode != 200 {
		t.Fatalf("get: %v %v", resp.StatusCode, err)
	}
	if b, _ := io.ReadAll(resp.Body); string(b) != "png2" {
		t.Fatalf("served %q", b)
	}
	for _, bad := range []string{"..%2F..%2Ft.db", "missing.png"} {
		req, _ = http.NewRequest("GET", e.srv.URL+"/api/items/1/attachments/"+bad, nil)
		req.Header.Set("Authorization", "Bearer "+tok)
		if resp, _ = http.DefaultClient.Do(req); resp.StatusCode != 404 {
			t.Fatalf("%s: got %d", bad, resp.StatusCode)
		}
	}
}

func TestSSE(t *testing.T) {
	e := setup(t)
	req, _ := http.NewRequest("GET", e.srv.URL+"/api/events", nil)
	req.Header.Set("Authorization", "Bearer "+tok)
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	if ct := resp.Header.Get("Content-Type"); ct != "text/event-stream" {
		t.Fatalf("content type %q", ct)
	}
	got := make(chan string, 1)
	go func() {
		sc := bufio.NewScanner(resp.Body)
		for sc.Scan() {
			if strings.HasPrefix(sc.Text(), "event: item.changed") {
				got <- sc.Text()
				return
			}
		}
	}()
	time.Sleep(50 * time.Millisecond)
	e.do(t, "POST", "/api/items", map[string]any{"title": "x"}, nil)
	select {
	case <-got:
	case <-time.After(time.Second):
		t.Fatal("no item.changed event")
	}
}

func TestShutdownEndpoint(t *testing.T) {
	home := t.TempDir()
	db, _ := sqlite.Open(filepath.Join(home, "t.db"))
	defer db.Close()
	called := make(chan struct{}, 1)
	h := New(&core.Service{Store: db, Clock: core.SystemClock{}}, timer.New(timer.DefaultConfig(), time.Now),
		events.NewBus(), tok, home, WithShutdown(func() { called <- struct{}{} }))
	srv := httptest.NewServer(h)
	defer srv.Close()
	resp, _ := http.Post(srv.URL+"/api/shutdown", "", nil)
	if resp.StatusCode != 401 {
		t.Fatalf("unauthenticated shutdown: %d", resp.StatusCode)
	}
	req, _ := http.NewRequest("POST", srv.URL+"/api/shutdown", nil)
	req.Header.Set("Authorization", "Bearer "+tok)
	resp, _ = http.DefaultClient.Do(req)
	if resp.StatusCode != 202 {
		t.Fatalf("shutdown: %d", resp.StatusCode)
	}
	select {
	case <-called:
	case <-time.After(time.Second):
		t.Fatal("shutdown callback not called")
	}
}

func TestHealthIncludesHome(t *testing.T) {
	e := setup(t)
	resp, _ := http.Get(e.srv.URL + "/api/health")
	var m map[string]any
	json.NewDecoder(resp.Body).Decode(&m)
	if m["home"] != e.home || m["pid"] == nil {
		t.Fatalf("%v", m)
	}
}

func TestCORSPreflight(t *testing.T) {
	e := setup(t)
	req, _ := http.NewRequest("OPTIONS", e.srv.URL+"/api/items", nil)
	req.Header.Set("Origin", "http://wails.localhost")
	req.Header.Set("Access-Control-Request-Method", "POST")
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	resp.Body.Close()
	if resp.StatusCode != 204 || resp.Header.Get("Access-Control-Allow-Origin") != "*" ||
		!strings.Contains(resp.Header.Get("Access-Control-Allow-Headers"), "Authorization") {
		t.Fatalf("%d %v", resp.StatusCode, resp.Header)
	}
	// Normal responses carry the header too, including errors.
	resp, _ = http.Get(e.srv.URL + "/api/items")
	resp.Body.Close()
	if resp.StatusCode != 401 || resp.Header.Get("Access-Control-Allow-Origin") != "*" {
		t.Fatalf("%d %v", resp.StatusCode, resp.Header)
	}
}

func TestEventsTokenQuery(t *testing.T) {
	e := setup(t)
	resp, err := http.Get(e.srv.URL + "/api/events?token=" + tok)
	if err != nil {
		t.Fatal(err)
	}
	resp.Body.Close()
	if resp.StatusCode != 200 {
		t.Fatalf("events with ?token: %d", resp.StatusCode)
	}
	// Only the event stream takes the token from the query.
	resp, _ = http.Get(e.srv.URL + "/api/items?token=" + tok)
	resp.Body.Close()
	if resp.StatusCode != 401 {
		t.Fatalf("items with ?token: %d", resp.StatusCode)
	}
}

func TestUIState(t *testing.T) {
	e := setup(t)
	var got any
	if code := e.do(t, "GET", "/api/ui/boards", nil, &got); code != 200 || got != nil {
		t.Fatalf("unset: %d %v", code, got)
	}
	boards := []any{map[string]any{"id": "main", "name": "Main", "widgets": []any{}}}
	if code := e.do(t, "PUT", "/api/ui/boards", boards, nil); code != 200 {
		t.Fatalf("put %d", code)
	}
	var back []map[string]any
	if code := e.do(t, "GET", "/api/ui/boards", nil, &back); code != 200 || len(back) != 1 || back[0]["name"] != "Main" {
		t.Fatalf("get %d %v", code, back)
	}
	var note string
	e.do(t, "PUT", "/api/ui/notes", "pasted\nstuff", nil)
	if code := e.do(t, "GET", "/api/ui/notes", nil, &note); code != 200 || note != "pasted\nstuff" {
		t.Fatalf("notes: %d %q", code, note)
	}
	if code := e.do(t, "GET", "/api/ui/nope", nil, nil); code != 404 {
		t.Fatalf("unknown key %d", code)
	}
	req, _ := http.NewRequest("PUT", e.srv.URL+"/api/ui/windows", strings.NewReader("{not json"))
	req.Header.Set("Authorization", "Bearer "+tok)
	resp, _ := http.DefaultClient.Do(req)
	resp.Body.Close()
	if resp.StatusCode != 400 {
		t.Fatalf("bad json %d", resp.StatusCode)
	}
}

// An <img> tag can't send headers, so attachment downloads take ?token= too.
func TestAttachmentTokenQuery(t *testing.T) {
	e := setup(t)
	var it model.Item
	e.do(t, "POST", "/api/items", map[string]any{"title": "x"}, &it)
	upload(t, e, it.ID, "shot.png", "png1")
	resp, err := http.Get(e.srv.URL + "/api/items/1/attachments/shot.png?token=" + tok)
	if err != nil {
		t.Fatal(err)
	}
	b, _ := io.ReadAll(resp.Body)
	resp.Body.Close()
	if resp.StatusCode != 200 || string(b) != "png1" {
		t.Fatalf("%d %q", resp.StatusCode, b)
	}
	resp, _ = http.Get(e.srv.URL + "/api/items/1/attachments/shot.png?token=wrong")
	resp.Body.Close()
	if resp.StatusCode != 401 {
		t.Fatalf("wrong token: %d", resp.StatusCode)
	}
}
