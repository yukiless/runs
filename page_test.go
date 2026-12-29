package main

import (
	"os"
	"strings"
	"testing"
)

func TestPage(t *testing.T) {
	for _, lang := range []string{"en", "ar"} {
		page := renderPage("test", lang)
		if !strings.Contains(page, `<html lang="`+lang+`">`) || !strings.Contains(page, `nonce="test"`) || !strings.Contains(page, `default-src 'none'`) {
			t.Fatal("missing document configuration")
		}
		for _, key := range []string{"__BUILD__", "__APP__", "__STYLE__", "__ARABIC__", "__ICONS__", "__INTER__", "__TOKEN__", "__LANG__", "__MARK__", "__NOTICES__", "__STRINGS__"} {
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
