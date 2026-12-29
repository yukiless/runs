package main

import (
	"bytes"
	"crypto/sha256"
	"fmt"
	"net/url"
	"os"
	"path/filepath"
	"testing"
)

func TestGallery(t *testing.T) {
	seen := map[string]bool{}
	for _, theme := range []string{"p3", "p4", "p5", "fata"} {
		for _, section := range []string{"home", "logon", "running", "tasks", "services", "drivers"} {
			id := theme + "-" + section
			p := gallery[id]
			u, err := url.Parse(p.URL)
			if err != nil || u.Scheme != "https" || (u.Host != "shared.akamai.steamstatic.com" && u.Host != "p3re.jp" && u.Host != "persona.atlus.com") || p.Size < 1 || p.Size > 4<<20 || len(p.Digest) != 64 || seen[p.Digest] {
				t.Fatal(id)
			}
			seen[p.Digest] = true
			if dir := os.Getenv("RUNS_ART_TEST"); dir != "" {
				t.Run(id, func(t *testing.T) {
					t.Parallel()
					if p.load(dir) == "" {
						t.Error("unavailable artwork")
					}
				})
			}
		}
	}
}
func TestArtworkCache(t *testing.T) {
	data := []byte("image")
	p := picture{Digest: fmt.Sprintf("%x", sha256.Sum256(data)), Size: 5, MIME: "image/png"}
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, p.Digest), data, 0600); err != nil {
		t.Fatal(err)
	}
	if p.load(dir) != "data:image/png;base64,aW1hZ2U=" || p.read(bytes.NewBufferString("other")) != nil || p.read(bytes.NewBufferString("images")) != nil {
		t.Fatal("artwork integrity")
	}
}
