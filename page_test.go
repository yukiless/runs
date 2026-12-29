package main

import (
	"os"
	"strings"
	"testing"
)

func TestPage(t *testing.T) {
	for _, lang := range []string{"en", "ar"} {
		page := renderPage("test", Settings{Language: lang})
		if !strings.Contains(page, `<html lang="`+lang+`" data-theme="runs">`) || !strings.Contains(page, `nonce="test"`) || !strings.Contains(page, `default-src 'none'`) {
			t.Fatal("missing document configuration")
		}
		for _, key := range []string{"__BUILD__", "__APP__", "__STYLE__", "__THEME__", "__THEMES__", "__NAVIGATION__", "__SCENES__", "__ARABIC__", "__ICONS__", "__INTER__", "__TOKEN__", "__LANG__", "__MARK__", "__PATCH_ART__", "__NOTICES__", "__STRINGS__"} {
			if strings.Contains(page, key) {
				t.Fatal(key)
			}
		}
		if len(page) > 1000000 {
			t.Fatal("WebView2 document size")
		}
		if path := os.Getenv("RUNS_UI_PATH"); lang == "en" && path != "" {
			if err := os.WriteFile(path, []byte(page), 0600); err != nil {
				t.Fatal(err)
			}
		}
	}
}

func TestNotesOnUpgrade(t *testing.T) {
	path := t.TempDir() + "/settings.json"
	if err := os.WriteFile(path, []byte(`{"language":"ar","history":[]}`), 0600); err != nil {
		t.Fatal(err)
	}
	settings, err := loadSettings(path)
	if err != nil {
		t.Fatal(err)
	}
	first := renderPage("test", settings)
	if !strings.Contains(first, `"showNotes":true`) || !strings.Contains(first, `"version":"`+appVersion+`"`) {
		t.Fatal("existing installs must see the new version")
	}
	settings.LastNotes = appVersion
	if err = storeSettings(path, settings); err != nil {
		t.Fatal(err)
	}
	saved, err := loadSettings(path)
	if err != nil || saved.Language != "ar" || saved.LastNotes != appVersion {
		t.Fatal("preferences lost", err)
	}
	if !strings.Contains(renderPage("test", saved), `"showNotes":false`) {
		t.Fatal("repeated notes")
	}
}

func TestThemePreference(t *testing.T) {
	path := t.TempDir() + "/settings.json"
	for _, choice := range []string{"p5", "p4", "p3", "fata", "runs"} {
		if err := storeSettings(path, Settings{Theme: choice, Language: "ar", LastNotes: appVersion}); err != nil {
			t.Fatal(err)
		}
		prefs, err := loadSettings(path)
		if err != nil || prefs.Theme != choice || !strings.Contains(renderPage("test", prefs), `lang="ar" data-theme="`+choice+`"`) {
			t.Fatal(choice, err)
		}
	}
	if themeName("other") != "runs" {
		t.Fatal("unexpected theme")
	}
}
