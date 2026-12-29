package release

import (
	_ "embed"
	"encoding/json"
	"fmt"
	"slices"
	"strings"
)

type Translation struct {
	Title string `json:"title"`
	Body  string `json:"body"`
}

type Feature struct {
	Icon    string      `json:"icon"`
	English Translation `json:"en"`
	Arabic  Translation `json:"ar"`
}

type Edition struct {
	Version string    `json:"version"`
	Items   []Feature `json:"items"`
}

//go:embed notes.json
var notesData []byte

var Notes = loadNotes()

func loadNotes() []Edition {
	var notes []Edition
	if err := json.Unmarshal(notesData, &notes); err != nil {
		panic(err)
	}
	if err := validateNotes(notes); err != nil {
		panic(err)
	}
	return notes
}

func validateNotes(notes []Edition) error {
	if len(notes) == 0 {
		return fmt.Errorf("missing patch notes")
	}
	var last [3]int
	for i, edition := range notes {
		v, err := Parse(edition.Version)
		if err != nil || (i > 0 && slices.Compare(v[:], last[:]) >= 0) {
			return fmt.Errorf("expected newest version first at %q", edition.Version)
		}
		last = v
		if len(edition.Items) == 0 {
			return fmt.Errorf("missing changes for %s", edition.Version)
		}
		for _, item := range edition.Items {
			for _, s := range []string{item.Icon, item.English.Title, item.English.Body, item.Arabic.Title, item.Arabic.Body} {
				if strings.TrimSpace(s) == "" || strings.ContainsAny(s, "\r\n") {
					return fmt.Errorf("incomplete patch notes for %s", edition.Version)
				}
			}
		}
	}
	return nil
}

func (e Edition) NewerThan(previous string) bool {
	current, err := Parse(e.Version)
	prior, oldErr := Parse(previous)
	return err == nil && (oldErr != nil || slices.Compare(current[:], prior[:]) > 0)
}

func (e Edition) Markdown() string {
	var b strings.Builder
	b.WriteString("## What’s new\n\n")
	for _, item := range e.Items {
		fmt.Fprintf(&b, "- **%s** — %s\n", item.English.Title, item.English.Body)
	}
	b.WriteString("\n## وش الجديد؟\n\n")
	for _, item := range e.Items {
		fmt.Fprintf(&b, "- **%s** — %s\n", item.Arabic.Title, item.Arabic.Body)
	}
	b.WriteString("\n---\n\nWindows 10 / 11 · x64 · [Download runs](https://github.com/yukiless/runs/releases/download/v" + e.Version + "/runs-Windows-x64.zip)\n")
	return b.String()
}
