package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"time"
)

type Change struct {
	ID          string `json:"id"`
	EntryID     string `json:"entryId"`
	Name        string `json:"name"`
	Before      []byte `json:"before"`
	After       []byte `json:"after"`
	Fingerprint string `json:"fingerprint"`
	At          int64  `json:"at"`
	State       string `json:"state"`
	Restored    bool   `json:"restored"`
}

type Settings struct {
	Theme     string   `json:"theme,omitempty"`
	LastNotes string   `json:"lastNotes,omitempty"`
	Language  string   `json:"language"`
	History   []Change `json:"history"`
	Pending   *Change  `json:"pending,omitempty"`
}

func themeName(name string) string {
	switch name {
	case "p5", "p4", "p3", "fata":
		return name
	}
	return "runs"
}

func loadSettings(path string) (Settings, error) {
	initial := Settings{Language: "en", History: []Change{}}
	b, err := os.ReadFile(path)
	if os.IsNotExist(err) {
		return initial, nil
	}
	if err != nil {
		return initial, err
	}
	var s Settings
	if err = json.Unmarshal(b, &s); err != nil {
		return initial, err
	}
	if s.Language != "ar" {
		s.Language = "en"
	}
	return s, nil
}

func storeSettings(path string, settings Settings) error {
	b, err := json.Marshal(settings)
	if err != nil {
		return err
	}
	file, err := os.CreateTemp(filepath.Dir(path), "settings-*.json")
	if err != nil {
		return err
	}
	defer os.Remove(file.Name())
	if _, err = file.Write(b); err == nil {
		err = file.Sync()
	}
	closeErr := file.Close()
	if err != nil {
		return err
	}
	if closeErr != nil {
		return closeErr
	}
	return os.Rename(file.Name(), path)
}

func (s *Settings) appendChange(change Change) {
	s.History = append([]Change{change}, s.History...)
	if len(s.History) > 100 {
		s.History = s.History[:100]
	}
	s.Pending = nil
}

func (s *Settings) reconcile(entries []Entry) {
	if s.Pending == nil {
		return
	}
	c := *s.Pending
	for _, e := range entries {
		if e.ID == c.EntryID && e.fingerprint == c.Fingerprint && bytes.Equal(e.approval, c.After) && e.State == c.State {
			s.appendChange(c)
			return
		}
	}
	s.Pending = nil
}

func matches(c Change, e Entry) bool {
	return e.Access == "editable" && e.ID == c.EntryID && c.Fingerprint == e.fingerprint &&
		c.State == e.State && bytes.Equal(c.After, e.approval) && approvalState(c.Before) != "unknown" && approvalState(c.Before) != e.State
}

func (s Settings) previous(e Entry) (Change, bool) {
	for _, c := range s.History {
		if c.EntryID == e.ID {
			return c, matches(c, e)
		}
	}
	return Change{}, false
}

func plan(old, now Entry, s Settings, desired string, at time.Time) (Change, error) {
	if old.ID == "" || old.ID != now.ID || now.Access != "editable" || old.Access != now.Access || old.State != now.State ||
		now.Kind != "logon" || now.Scope != "user" || (now.source != "Run" && now.source != "StartupFolder") ||
		old.fingerprint != now.fingerprint || !bytes.Equal(old.approval, now.approval) || hazard(now) != "" || now.App == "" ||
		now.State != approvalState(now.approval) || now.State == "unknown" {
		return Change{}, errors.New("stale")
	}
	target := nextApproval(now.State, at)
	previous, reverting := s.previous(now)
	if reverting {
		target = previous.Before
	}
	if desired != approvalState(target) {
		return Change{}, errors.New("stale")
	}
	return Change{
		ID: digest(now.ID, at.String()), EntryID: now.ID, Name: now.Name,
		Before: now.approval, After: target, Fingerprint: now.fingerprint,
		At: at.UnixMilli(), State: desired, Restored: reverting,
	}, nil
}

type approvalStore interface {
	read() ([]byte, error)
	write([]byte) error
}

func commitChange(c Change, reg approvalStore, s *Settings, save func(Settings) error) string {
	current, err := reg.read()
	if err != nil || !bytes.Equal(current, c.Before) {
		return "stale"
	}
	pending := *s
	pending.Pending = &c
	if save(pending) != nil {
		return "saveError"
	}
	current, err = reg.read()
	if err != nil || !bytes.Equal(current, c.Before) {
		save(*s)
		return "stale"
	}
	if err = reg.write(c.After); err != nil {
		save(*s)
		return "blocked"
	}
	*s = pending
	current, err = reg.read()
	if err != nil || !bytes.Equal(current, c.After) {
		return "check"
	}
	s.appendChange(c)
	if save(*s) != nil {
		return "check"
	}
	return "changed"
}
