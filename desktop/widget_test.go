package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

func kinds(list []winState) string {
	out := ""
	for _, st := range list {
		out += st.ID + ":" + st.Kind + " "
	}
	return out
}

func TestWidgetOnlySplit(t *testing.T) {
	saved := []winState{
		{ID: "d", Kind: "dashboard", BoardID: "main"},
		{ID: "s", Kind: "side", Bounds: rect{10, 20, 300, 900}},
		{ID: "w", Kind: "widget", Widget: &widgetRef{Type: "today"}},
	}
	side, held := widgetOnly(saved)
	if side.ID != "s" || side.Bounds != saved[1].Bounds {
		t.Errorf("side = %+v, want the saved one where it was", side)
	}
	if got := kinds(held); got != "d:dashboard w:widget " {
		t.Errorf("held = %q", got)
	}

	side, held = widgetOnly(nil)
	if side.Kind != "side" || len(held) != 0 {
		t.Errorf("nothing saved: side = %+v, held = %v", side, held)
	}
}

func TestWantsWidget(t *testing.T) {
	for _, c := range []struct {
		args []string
		want bool
	}{
		{nil, false},
		{[]string{`C:\bin\tcc-desktop.exe`}, false},
		{[]string{`C:\bin\tcc-desktop.exe`, "--widget"}, true},
		{[]string{"-widget"}, true},
	} {
		if got := wantsWidget(c.args); got != c.want {
			t.Errorf("wantsWidget(%q) = %v", c.args, got)
		}
	}
}

// Windows held back by a widget-only start stay in the saved list, or the
// dashboard layout would be lost the first time the widget moved.
func TestSaveKeepsHeldWindows(t *testing.T) {
	var got []winState
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		json.NewDecoder(r.Body).Decode(&got)
	}))
	defer srv.Close()
	s := newShell(srv.URL, "t")
	s.wins["s"] = &entry{st: winState{ID: "s", Kind: "side"}}
	s.order = []string{"s"}
	s.held = []winState{{ID: "d", Kind: "dashboard"}}
	s.saveNow()
	if k := kinds(got); k != "s:side d:dashboard " {
		t.Errorf("saved %q", k)
	}
}
