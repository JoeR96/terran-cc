package api

import (
	"strings"
	"testing"

	"terrancc/internal/model"
	"terrancc/internal/strength/strengthtest"
)

func TestAddingAHabitGoesTo99Strength(t *testing.T) {
	e := newStrengthEnv(t)
	hs := strengthtest.SeedHabits()
	hs[2].Archived = true // Morning weigh-in
	e.fake.SetHabits(hs)
	e.connect()

	var d model.HabitDay
	desk := map[string]any{"name": "Standing desk", "type": "count", "target": 4, "step": 1, "icon": "🚶"}
	if c := e.call("POST", "/api/habits", desk, &d); c != 201 || d.Name != "Standing desk" || d.Target != 4 || d.Minimum != 1 || d.Kind != "counter" || d.Order != 6 || d.Icon != "🚶" {
		t.Fatalf("add: %d %+v", c, d)
	}
	if c := e.call("POST", "/api/habits/standing%20desk/log", nil, &d); c != 200 || d.Value != 1 {
		t.Fatalf("log the new habit: %d %+v", c, d)
	}

	// An archived one comes back as it was.
	if c := e.call("POST", "/api/habits", map[string]any{"name": "morning weigh-in", "type": "numeric"}, &d); c != 201 || d.RemoteID != hs[2].ID || d.Unit != "kg" {
		t.Fatalf("restore: %d %+v", c, d)
	}

	writes := len(e.fake.Writes())
	var bad struct{ Error string }
	for _, body := range []map[string]any{
		desk, // already there
		{"name": "", "type": "check"},
		{"name": "Read", "type": "sometimes"},
		{"name": "Read", "type": "count", "target": 2, "minimum": 3},
	} {
		if c := e.call("POST", "/api/habits", body, &bad); c != 400 || bad.Error == "" {
			t.Errorf("%v: %d %q", body, c, bad.Error)
		}
	}
	if n := len(e.fake.Writes()); n != writes {
		t.Errorf("refused habits were sent: %d writes, want %d", n, writes)
	}

	e.fake.Down(503)
	if c := e.call("POST", "/api/habits", map[string]any{"name": "Read", "type": "check"}, &bad); c != 502 || !strings.Contains(bad.Error, "may not have been added") {
		t.Errorf("offline: %d %q", c, bad.Error)
	}
}
