package main

import (
	"bytes"
	"crypto/ed25519"
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"log"
	"os"
	"os/exec"
	"runs/internal/release"
)

func configure(repo string) error {
	existing, err := exec.Command("gh", "variable", "list", "--repo", repo, "--json", "name").Output()
	if err != nil {
		return err
	}
	if bytes.Contains(existing, []byte(`"RUNS_PUBLIC_KEY"`)) {
		return fmt.Errorf("runs signing is already configured")
	}
	pub, key, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		return err
	}
	cmd := exec.Command("gh", "secret", "set", "RUNS_SIGNING_SEED", "--repo", repo)
	cmd.Stdin = bytes.NewBufferString(hex.EncodeToString(key.Seed()))
	cmd.Stderr = os.Stderr
	if err = cmd.Run(); err != nil {
		return err
	}
	cmd = exec.Command("gh", "variable", "set", "RUNS_PUBLIC_KEY", "--repo", repo, "--body", hex.EncodeToString(pub))
	cmd.Stderr = os.Stderr
	return cmd.Run()
}

func sign() error {
	seed, err := hex.DecodeString(os.Getenv("RUNS_SIGNING_SEED"))
	if err != nil || len(seed) != ed25519.SeedSize {
		return release.ErrInvalid
	}
	key := ed25519.NewKeyFromSeed(seed)
	pub := os.Getenv("RUNS_PUBLIC_KEY")
	if hex.EncodeToString(key.Public().(ed25519.PublicKey)) != pub {
		return release.ErrInvalid
	}
	data, err := os.ReadFile(release.Asset)
	if err != nil {
		return err
	}
	repo, version := os.Getenv("GITHUB_REPOSITORY_ID"), os.Getenv("RUNS_VERSION")
	msg, err := release.Message(repo, version, data)
	if err != nil {
		return err
	}
	signature := ed25519.Sign(key, msg)
	if err = release.Verify(pub, repo, version, data, signature); err != nil {
		return err
	}
	return os.WriteFile(release.Signature, signature, 0644)
}

func main() {
	var err error
	switch {
	case len(os.Args) == 3 && os.Args[1] == "init":
		err = configure(os.Args[2])
	case len(os.Args) == 3 && os.Args[1] == "notes":
		current := release.Notes[0]
		err = os.WriteFile(os.Args[2], []byte(current.Markdown()), 0644)
		if err == nil {
			fmt.Println(current.Version)
		}
	case len(os.Args) == 2 && os.Args[1] == "sign":
		err = sign()
	default:
		err = fmt.Errorf("expected init OWNER/REPO, notes FILE or sign")
	}
	if err != nil {
		log.Fatal(err)
	}
}
