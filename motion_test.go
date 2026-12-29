package main

import (
	"bytes"
	"encoding/base64"
	"image"
	"image/color"
	"image/gif"
	"strings"
	"testing"
)

func TestLocalMotion(t *testing.T) {
	dir := t.TempDir()
	var b bytes.Buffer
	frame := image.NewPaletted(image.Rect(0, 0, 2, 2), color.Palette{color.Black, color.White})
	if err := gif.EncodeAll(&b, &gif.GIF{Image: []*image.Paletted{frame, frame}, Delay: []int{5, 5}}); err != nil {
		t.Fatal(err)
	}
	src := "data:image/gif;base64," + base64.StdEncoding.EncodeToString(b.Bytes())
	for _, key := range []string{"p4-logon", "p3-running", "p5-exit", "fata-settings"} {
		if !saveMotion(dir, key, src) || readMotion(dir, key) != src || saveMotion(dir, key, "data:image/gif;base64,AAAA") || readMotion(dir, key) != src || !saveMotion(dir, key, "") || readMotion(dir, key) != "" {
			t.Fatal(key)
		}
	}
	for _, key := range []string{"p4-../logon", "runs-logon", "../p3-running", "p3-", "p3-..", "-exit"} {
		if saveMotion(dir, key, src) {
			t.Fatal(key)
		}
	}
}

func TestGoldenMedia(t *testing.T) {
	dir := t.TempDir()
	for _, section := range []string{"logon", "running", "tasks", "services", "drivers"} {
		key := "p4-" + section
		if !strings.HasPrefix(sceneMedia(dir, key), "data:image/webp;base64,") {
			t.Fatal(key)
		}
	}
}

func TestBundledStills(t *testing.T) {
	seen := map[string]bool{}
	for _, theme := range []string{"p3", "p5"} {
		for _, section := range []string{"logon", "running", "tasks", "services", "drivers"} {
			key := theme + "-" + section
			data := packedScene(key)
			if !strings.HasPrefix(data, "data:image/webp;base64,") || seen[data] || gallery[key].URL != "" || sceneMedia(t.TempDir(), key) != "" {
				t.Fatal(key)
			}
			seen[data] = true
		}
	}
}
