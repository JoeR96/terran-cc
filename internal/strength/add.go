package strength

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"strings"

	"terrancc/internal/model"
)

// habitDef is HabitDto (GET /habits) and, without the id, the body of POST
// /habits.
type habitDef struct {
	ID       string  `json:"id,omitempty"`
	Name     string  `json:"name"`
	Type     string  `json:"type"`
	Target   float64 `json:"target"`
	Minimum  float64 `json:"minimum"`
	Unit     *string `json:"unit"`
	Order    int     `json:"order"`
	Icon     *string `json:"icon"`
	Step     float64 `json:"step,omitempty"`
	Archived bool    `json:"archived,omitempty"`
}

// remoteTypes maps Terran CC's habit types onto 99-Strength's.
var remoteTypes = map[model.HabitType]string{
	model.HabitCount: "Counter", model.HabitAmount: "Counter",
	model.HabitCheck: "Checkbox", model.HabitNumeric: "Numeric",
}

// iconKey is the 99-Strength icon key for an emoji Terran CC draws; anything
// else goes through as it is.
func iconKey(icon string) string {
	if icon == "🥩" {
		return "meat" // three keys share this one
	}
	for key, e := range icons {
		if e == icon {
			return key
		}
	}
	return icon
}

// AddHabit creates a habit in 99-Strength. A habit archived there under the
// same name comes back instead, with its own settings and history. Unlike a
// log this is not queued: it needs 99-Strength to answer. minimum 0 is 1, or
// the target when that is lower.
func (s *Service) AddHabit(ctx context.Context, h model.Habit, minimum float64) (model.HabitDay, error) {
	h.Name = strings.TrimSpace(h.Name)
	kind, ok := remoteTypes[h.Type]
	switch {
	case h.Name == "":
		return model.HabitDay{}, invalid("a habit needs a name")
	case !ok:
		return model.HabitDay{}, invalid("habit type %q: use count, amount, check or numeric", h.Type)
	}
	if kind == "Checkbox" || h.Target == 0 {
		h.Target = 1
	}
	if minimum == 0 {
		minimum = min(1, h.Target)
	}
	if h.Target < 0 || minimum < 0 || minimum > h.Target {
		return model.HabitDay{}, invalid("the minimum must be above 0 and at most the target")
	}

	s.mu.Lock()
	cfg := s.cfg
	s.mu.Unlock()
	if !cfg.Connected {
		return model.HabitDay{}, ErrNotConnected
	}
	if cfg.NeedsToken {
		return model.HabitDay{}, fmt.Errorf("%w: renew it with \"tcc strength connect\"", ErrRejected)
	}
	token, err := s.tokens.Get()
	if err != nil {
		return model.HabitDay{}, fmt.Errorf("%w: the stored token is missing", ErrRejected)
	}
	r := &remote{base: cfg.BaseURL, token: token, http: s.http}

	var all []habitDef
	if err := r.do(ctx, "GET", "/habits?includeArchived=true", nil, &all); err != nil {
		return model.HabitDay{}, addErr(err, token)
	}
	id, order := "", 0
	for _, old := range all {
		order = max(order, old.Order)
		if !strings.EqualFold(strings.TrimSpace(old.Name), h.Name) {
			continue
		}
		if !old.Archived {
			return model.HabitDay{}, invalid("99-Strength already has a habit named %q", old.Name)
		}
		if old.Type != kind {
			return model.HabitDay{}, invalid("99-Strength has an archived %s habit named %q; rename or restore it there", strings.ToLower(old.Type), old.Name)
		}
		id = old.ID
	}
	if id != "" {
		err = r.do(ctx, "POST", "/habits/"+url.PathEscape(id)+"/unarchive", nil, nil)
	} else {
		body := habitDef{Name: h.Name, Type: kind, Target: h.Target, Minimum: minimum, Order: order + 1, Step: h.Step}
		if h.Unit != "" {
			body.Unit = &h.Unit
		}
		if h.Icon != "" {
			key := iconKey(h.Icon)
			body.Icon = &key
		}
		var made habitDef
		err = r.do(ctx, "POST", "/habits", body, &made)
		id = made.ID
	}
	if err != nil {
		return model.HabitDay{}, addErr(err, token)
	}

	s.Sync(ctx)
	s.mu.Lock()
	defer s.mu.Unlock()
	for _, d := range s.dayLocked().Habits {
		if d.RemoteID == id {
			return d, nil
		}
	}
	// Created, but today could not be read back; the next round shows it.
	return model.HabitDay{Habit: h, Source: model.SourceStrength, RemoteID: id, Minimum: minimum}, nil
}

func addErr(err error, token string) error {
	var he *HTTPError
	switch {
	case unauthorized(err):
		return ErrRejected
	case retryable(err):
		return fmt.Errorf("%w, so the habit may not have been added; check \"tcc habit\" before you try again", ErrUnreachable)
	case errors.As(err, &he) && he.Status == http.StatusForbidden:
		return fmt.Errorf("%w: it may not add habits", ErrRejected)
	}
	return invalid("%s", redact(err.Error(), token))
}
