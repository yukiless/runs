package release

import (
	"strings"
	"testing"
)

func TestReleaseNotes(t *testing.T) {
	for _, edition := range Notes {
		md := edition.Markdown()
		for _, item := range edition.Items {
			for _, value := range []string{edition.Version, item.English.Title, item.English.Body, item.Arabic.Title, item.Arabic.Body} {
				if !strings.Contains(md, value) {
					t.Fatalf("release %s omits %s", edition.Version, value)
				}
			}
		}
	}
	current := Edition{Version: "1.2.10"}
	if !current.NewerThan("") || !current.NewerThan("1.2.9") || current.NewerThan("1.2.10") || current.NewerThan("1.3.0") {
		t.Fatal("show notes only once per new edition")
	}
}

func TestIncompleteNotes(t *testing.T) {
	sample := Notes[0]
	incomplete := sample.Items[0]
	incomplete.Arabic.Body = ""
	for _, bad := range [][]Edition{
		nil, {sample, sample}, {Notes[1], sample}, {{Version: "1.2.3"}}, {{Version: "1.2.3", Items: []Feature{incomplete}}}, {{Version: "bad", Items: sample.Items}},
	} {
		if validateNotes(bad) == nil {
			t.Fatal("invalid notes accepted")
		}
	}
}
