package main

import (
	"crypto/ed25519"
	"crypto/rand"
	"encoding/hex"
	"os"
	"runs/internal/release"
	"testing"
)

func TestSign(t *testing.T) {
	t.Chdir(t.TempDir())
	data := []byte("MZtest")
	if err := os.WriteFile(release.Asset, data, 0600); err != nil {
		t.Fatal(err)
	}
	pub, key, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	t.Setenv("RUNS_SIGNING_SEED", hex.EncodeToString(key.Seed()))
	t.Setenv("RUNS_PUBLIC_KEY", hex.EncodeToString(pub))
	t.Setenv("GITHUB_REPOSITORY_ID", "123")
	t.Setenv("RUNS_VERSION", "1.2.11")
	if err = sign(); err != nil {
		t.Fatal(err)
	}
	signature, err := os.ReadFile(release.Signature)
	if err != nil {
		t.Fatal(err)
	}
	if err = release.Verify(hex.EncodeToString(pub), "123", "1.2.11", data, signature); err != nil {
		t.Fatal(err)
	}
	t.Setenv("RUNS_PUBLIC_KEY", "")
	if sign() == nil {
		t.Fatal("signed with unpaired key")
	}
	t.Setenv("RUNS_SIGNING_SEED", "")
	if sign() == nil {
		t.Fatal("signed without key")
	}
}
