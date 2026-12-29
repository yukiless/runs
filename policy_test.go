package main

import (
	"bytes"
	"errors"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func sampleEntry() Entry {
	path := `C:\Users\T\AppData\Roaming\Spotify\Spotify.exe`
	e := Entry{Kind: "logon", Key: "Spotify", Name: "Spotify", App: recognized(path), State: "enabled", Scope: "user", Path: path, source: "Run", ID: digest("id"), fingerprint: digest(path)}
	classify(&e, true)
	return e
}

func TestAlwaysProtected(t *testing.T) {
	cases := []struct{ key, kind, reason string }{
		{"LSASS.exe", "running", "core"}, {"WinLogon.exe", "running", "core"}, {"csrss.exe", "running", "core"}, {"SMSS.exe", "running", "core"},
		{"RPCss", "services", "rpc"}, {"dComLAUNCH", "services", "rpc"}, {"BFE", "services", "security"}, {"WdFilter", "drivers", "security"},
		{"WinDefend", "services", "security"}, {"MpsSvc", "services", "security"}, {"Dhcp", "services", "network"}, {"Schedule", "services", "schedule"},
		{"EventLog", "services", "events"}, {"wuauserv", "services", "updates"}, {"Example", "drivers", "driver"},
		{"SecurityHealth", "logon", "security"}, {"Family Safety", "logon", "security"}, {"WpcMonSvc", "services", "security"},
	}
	for _, c := range cases {
		e := sampleEntry()
		e.Kind = c.kind
		e.Key = c.key
		classify(&e, true)
		if e.Access != "protected" || e.Reason != c.reason {
			t.Errorf("%s: %s %s", c.key, e.Access, e.Reason)
		}
	}
	for _, mutate := range []func(*Entry){
		func(e *Entry) { e.source = "RunOnce" },
		func(e *Entry) { e.Path = `C:\Windows\System32\Spotify.exe` },
		func(e *Entry) { e.Kind = "tasks"; e.Location = `\Microsoft\Windows\Maintenance` },
	} {
		e := sampleEntry()
		mutate(&e)
		classify(&e, true)
		if e.Access != "protected" {
			t.Errorf("not protected: %+v", e)
		}
	}
}

func TestReadOnlyAndScope(t *testing.T) {
	cases := []struct {
		kind, scope, app, state string
		signed                  bool
		window                  uintptr
		access                  string
	}{
		{"logon", "user", "Spotify", "enabled", true, 0, "editable"},
		{"logon", "user", "Spotify", "enabled", false, 0, "readonly"},
		{"logon", "user", "Spotify", "unknown", true, 0, "readonly"},
		{"logon", "user", "", "enabled", true, 0, "readonly"},
		{"logon", "machine", "Spotify", "enabled", true, 0, "readonly"},
		{"tasks", "user", "Spotify", "enabled", true, 0, "readonly"},
		{"services", "machine", "Spotify", "enabled", true, 0, "readonly"},
		{"running", "user", "Spotify", "running", true, 3, "closable"},
		{"running", "user", "Spotify", "running", false, 3, "readonly"},
		{"running", "user", "Spotify", "running", true, 0, "readonly"},
		{"running", "machine", "Spotify", "running", true, 3, "readonly"},
	}
	for _, c := range cases {
		e := sampleEntry()
		e.Kind, e.Scope, e.App, e.State, e.window = c.kind, c.scope, c.app, c.state, c.window
		classify(&e, c.signed)
		if e.Access != c.access {
			t.Errorf("%+v: %s", c, e.Access)
		}
	}
}

func TestPathAndName(t *testing.T) {
	for cmd, want := range map[string]string{
		`"C:\Program Files\Steam\steam.exe" -silent`:                       "Steam",
		`"C:\Users\عبدالله\Discord\Update.exe" --processStart Discord.exe`: "Discord",
		`C:\apps\StEaM.ExE -silent`:                                        "Steam",
		`C:\apps\notsteam.exe`:                                             "",
		`C:\apps\update.exe --processStart Discord.exe`:                    "",
		`"C:\apps\Spotify.exe`:                                             "",
		`"C:\apps\anything.exe" C:\Spotify.exe`:                            "",
	} {
		if got := recognized(executable(cmd)); got != want {
			t.Errorf("%q: %q", cmd, got)
		}
	}
}

func TestFormats(t *testing.T) {
	if approvalState(nil) != "enabled" || approvalState([]byte{}) != "unknown" || approvalState([]byte{2}) != "unknown" {
		t.Fatal("invalid default")
	}
	for i := 0; i < 256; i++ {
		b := make([]byte, 12)
		b[0] = byte(i)
		want := "unknown"
		if i == 2 {
			want = "enabled"
		}
		if i == 3 {
			want = "disabled"
		}
		if approvalState(b) != want {
			t.Errorf("unexpected state for %d", i)
		}
	}
	if nextApproval("unknown", time.Now()) != nil {
		t.Fatal("unknown request")
	}
}

func TestPlanRejectsChangedTarget(t *testing.T) {
	old := sampleEntry()
	for _, mutate := range []func(*Entry){
		func(e *Entry) { e.ID = "other" },
		func(e *Entry) { e.State = "disabled" },
		func(e *Entry) { e.fingerprint = "replacement" },
		func(e *Entry) { e.approval = nextApproval("disabled", time.Now()) },
		func(e *Entry) { e.Scope = "machine" },
		func(e *Entry) { e.Access = "readonly" },
		func(e *Entry) { e.Access = "protected" },
		func(e *Entry) { e.source = "RunOnce" },
		func(e *Entry) { e.Key = "securityhealth" },
		func(e *Entry) { e.source = "Run32" },
		func(e *Entry) { e.Kind = "services" },
	} {
		fresh := old
		mutate(&fresh)
		if _, err := plan(old, fresh, Settings{}, "disabled", time.Now()); err == nil {
			t.Errorf("accepted: %+v", fresh)
		}
	}
}

type fakeApproval struct {
	b      []byte
	writes int
	fail   bool
}

func (f *fakeApproval) read() ([]byte, error) { return f.b, nil }
func (f *fakeApproval) write(b []byte) error {
	if f.fail {
		return errors.New("denied")
	}
	f.writes++
	f.b = b
	return nil
}

func TestDisableAndUndo(t *testing.T) {
	for _, initial := range [][]byte{nil, nextApproval("disabled", time.Now()), nextApproval("enabled", time.Now())} {
		e := sampleEntry()
		e.approval = initial
		e.State = approvalState(initial)
		s := Settings{Language: "ar"}
		desired := "disabled"
		if e.State == "disabled" {
			desired = "enabled"
		}
		c, err := plan(e, e, s, desired, time.Now())
		if err != nil {
			t.Fatal(err)
		}
		reg := &fakeApproval{b: initial}
		dir := t.TempDir()
		path := filepath.Join(dir, "settings.json")
		save := func(s Settings) error { return storeSettings(path, s) }
		if result := commitChange(c, reg, &s, save); result != "changed" || approvalState(reg.b) == e.State {
			t.Fatal(result)
		}
		stored, err := loadSettings(path)
		if err != nil || len(stored.History) != 1 || stored.Pending != nil || stored.Language != "ar" {
			t.Fatal("persistence")
		}
		e.State = c.State
		e.approval = reg.b
		if latest, ok := stored.previous(e); !ok || latest.ID != c.ID {
			t.Fatal("undo missing")
		}
		previous, err := plan(e, e, stored, approvalState(initial), time.Now())
		if err != nil {
			t.Fatal(err)
		}
		if result := commitChange(previous, reg, &s, save); result != "changed" || !bytes.Equal(reg.b, initial) || (reg.b == nil) != (initial == nil) {
			t.Fatal("restore did not preserve original")
		}
		if _, err := plan(e, e, s, e.State, time.Now()); err == nil {
			t.Fatal("outdated undo")
		}
		if reg.writes != 2 {
			t.Fatal("write count")
		}
	}
}

func TestNoWriteOnFailure(t *testing.T) {
	e := sampleEntry()
	s := Settings{}
	c, err := plan(e, e, s, "disabled", time.Now())
	if err != nil {
		t.Fatal(err)
	}
	reg := &fakeApproval{}
	save := func(Settings) error { return nil }
	if got := commitChange(c, reg, &s, func(Settings) error { return errors.New("disk full") }); got != "saveError" {
		t.Fatal(got)
	}
	if got := commitChange(c, reg, &s, func(Settings) error { reg.b = c.After; return nil }); got != "stale" {
		t.Fatal(got)
	}
	reg.b = nil
	reg.fail = true
	if got := commitChange(c, reg, &s, save); got != "blocked" {
		t.Fatal(got)
	}
	if len(s.History) > 0 || reg.writes > 0 {
		t.Fatal("failed change recorded")
	}
}

func TestRecovery(t *testing.T) {
	e := sampleEntry()
	s := Settings{}
	c, _ := plan(e, e, s, "disabled", time.Now())
	s.Pending = &c
	s.reconcile([]Entry{e})
	if len(s.History) != 0 {
		t.Fatal("phantom change")
	}
	s.Pending = &c
	e.approval = c.After
	e.State = c.State
	s.reconcile([]Entry{e})
	if len(s.History) != 1 || s.Pending != nil {
		t.Fatal("lost change")
	}
	dir := t.TempDir()
	p := filepath.Join(dir, "settings.json")
	initial, err := loadSettings(p)
	if err != nil || initial.Language != "en" {
		t.Fatal("language")
	}
	if err = os.WriteFile(p, []byte("{"), 0600); err != nil {
		t.Fatal(err)
	}
	if _, err = loadSettings(p); err == nil {
		t.Fatal("corrupt settings")
	}
}

func TestRobloxLogonSwitch(t *testing.T) {
	for _, source := range []string{"Run", "StartupFolder"} {
		raw := `"C:\Users\سعد\AppData\Local\Roblox\Versions\version-9a\RobloxPlayerBeta.exe" --start`
		file := executable(raw)
		e := Entry{Kind: "logon", ID: "user-roblox", Scope: "user", Key: "RobloxPlayerBeta", Name: "RobloxPlayerBeta", State: "enabled", source: source, Path: file, App: recognized(file), fingerprint: digest(raw, file)}
		classify(&e, true)
		if e.App != "Roblox" || e.Access != "editable" {
			t.Fatalf("%s: %+v", source, e)
		}
		current := e
		var settings Settings
		reg := &fakeApproval{}
		for _, desired := range []string{"disabled", "enabled", "disabled", "enabled"} {
			change, err := plan(current, current, settings, desired, time.Now())
			if err != nil {
				t.Fatal(err)
			}
			if result := commitChange(change, reg, &settings, func(Settings) error { return nil }); result != "changed" {
				t.Fatal(result)
			}
			current.approval = reg.b
			current.State = approvalState(reg.b)
			classify(&current, true)
			if current.State != desired || current.Access != "editable" {
				t.Fatalf("got %+v", current)
			}
			if _, err := plan(current, current, settings, desired, time.Now()); err == nil {
				t.Fatal("repeated event inverted state")
			}
		}
		if reg.b != nil || reg.writes != 4 {
			t.Fatal("original setting not restored")
		}
		for _, key := range []string{"SecurityHealth", "WpcMonSvc", "Defender"} {
			changed := e
			changed.Key = key
			classify(&changed, true)
			if changed.Access != "protected" {
				t.Fatal("security must take priority")
			}
		}
		e.Scope = "machine"
		classify(&e, true)
		if e.Access != "readonly" {
			t.Fatal("shared entry")
		}
	}
}
