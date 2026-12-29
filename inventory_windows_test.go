package main

import (
	"testing"

	"golang.org/x/sys/windows"
)

func TestLocalInventory(t *testing.T) {
	var s Scan
	for _, section := range []string{"logon", "services", "drivers", "running", "tasks"} {
		group := inventory(section)
		for _, e := range group.Entries {
			if e.Kind != section {
				t.Fatalf("unexpected category %s", e.Kind)
			}
		}
		s.Entries = append(s.Entries, group.Entries...)
	}
	found := map[string]bool{}
	ids := map[string]bool{}
	for _, e := range s.Entries {
		found[e.Kind] = true
		if e.ID == "" || ids[e.ID] {
			t.Fatalf("duplicate identity in %s", e.Kind)
		}
		ids[e.ID] = true
		if e.Access == "editable" && (e.Kind != "logon" || e.Scope != "user" || e.source != "Run" && e.source != "StartupFolder") {
			t.Fatal("unexpected writable entry")
		}
		if e.Access == "closable" && (e.Kind != "running" || e.Scope != "user" || e.window == 0) {
			t.Fatal("unexpected close target")
		}
		if e.Kind == "drivers" && e.Access != "protected" {
			t.Fatal("unprotected driver")
		}
	}
	for _, k := range []string{"services", "drivers", "running", "tasks"} {
		if !found[k] {
			t.Errorf("no %s entries found", k)
		}
	}
}

func TestWindowsPathGuard(t *testing.T) {
	root, err := windows.GetSystemWindowsDirectory()
	if err != nil {
		t.Fatal(err)
	}
	if trusted(root+`\explorer.exe`) || trusted(`\\host\share\Steam.exe`) || trusted(`..\Spotify.exe`) {
		t.Fatal("untrusted location")
	}
}
