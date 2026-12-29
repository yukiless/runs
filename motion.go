package main

import (
	"bytes"
	"encoding/base64"
	"errors"
	"image"
	_ "image/gif"
	_ "image/jpeg"
	_ "image/png"
	"io"
	"os"
	"path/filepath"
	"strings"
)

const maxMotion = 12 << 20

func motionKey(key string) bool {
	theme, section, ok := strings.Cut(key, "-")
	if !ok || theme == "runs" || themeName(theme) != theme {
		return false
	}
	switch section {
	case "logon", "running", "tasks", "services", "drivers", "settings", "exit":
		return true
	}
	return false
}

func sceneMedia(dir, key string) string {
	if !motionKey(key) {
		return ""
	}
	if src := readMotion(dir, key); src != "" {
		return src
	}
	if !strings.HasPrefix(key, "p4-") {
		return ""
	}
	return packedScene(key)
}

func packedScene(key string) string {
	if !motionKey(key) {
		return ""
	}
	data, err := assets.ReadFile("ui/motion/" + key + ".webp")
	if err != nil {
		return ""
	}
	return "data:image/webp;base64," + base64.StdEncoding.EncodeToString(data)
}

func motionType(b []byte) string {
	if len(b) > maxMotion {
		return ""
	}
	cfg, format, err := image.DecodeConfig(bytes.NewReader(b))
	if err != nil || cfg.Width < 1 || cfg.Height < 1 || cfg.Width > 4096 || cfg.Height > 4096 {
		return ""
	}
	switch format {
	case "gif", "png", "jpeg":
		return "data:image/" + format + ";base64,"
	}
	return ""
}

func readMotion(dir, key string) string {
	if !motionKey(key) {
		return ""
	}
	f, err := os.Open(filepath.Join(dir, key+".media"))
	if err != nil {
		return ""
	}
	defer f.Close()
	b, err := io.ReadAll(io.LimitReader(f, maxMotion+1))
	prefix := motionType(b)
	if err != nil || prefix == "" {
		return ""
	}
	return prefix + base64.StdEncoding.EncodeToString(b)
}

func saveMotion(dir, key, src string) bool {
	if !motionKey(key) {
		return false
	}
	path := filepath.Join(dir, key+".media")
	if src == "" {
		err := os.Remove(path)
		return err == nil || errors.Is(err, os.ErrNotExist)
	}
	prefix, enc, ok := strings.Cut(src, ",")
	if !ok || len(enc) > base64.StdEncoding.EncodedLen(maxMotion) {
		return false
	}
	data, err := base64.StdEncoding.DecodeString(enc)
	if err != nil || motionType(data) != prefix+"," || os.MkdirAll(dir, 0700) != nil {
		return false
	}
	f, err := os.CreateTemp(dir, "motion-*")
	if err != nil {
		return false
	}
	defer os.Remove(f.Name())
	_, err = f.Write(data)
	return f.Close() == nil && err == nil && os.Rename(f.Name(), path) == nil
}
