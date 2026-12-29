package release

import (
	"context"
	"crypto/ed25519"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"slices"
	"strings"
	"time"
)

type Client struct {
	Repository string
	PublicKey  string
	Version    string
	transport  http.RoundTripper
}

type asset struct {
	ID     int64  `json:"id"`
	Name   string `json:"name"`
	Size   int64  `json:"size"`
	Digest string `json:"digest"`
	State  string `json:"state"`
}

type metadata struct {
	Tag        string  `json:"tag_name"`
	Draft      bool    `json:"draft"`
	Prerelease bool    `json:"prerelease"`
	Assets     []asset `json:"assets"`
}

type Update struct {
	Version   string
	Binary    []byte
	Signature []byte
}

func (c Client) Enabled() bool {
	key, err := hex.DecodeString(c.PublicKey)
	return ValidID(c.Repository) && err == nil && len(key) == ed25519.PublicKeySize
}

func redirect(req *http.Request, via []*http.Request) error {
	if len(via) > 3 || req.URL.Scheme != "https" || req.URL.User != nil || len(via) == 0 || via[0].Header.Get("Accept") != "application/octet-stream" {
		return ErrInvalid
	}
	switch req.URL.Host {
	case "release-assets.githubusercontent.com", "objects.githubusercontent.com":
		return nil
	}
	return ErrInvalid
}

func (c Client) get(ctx context.Context, endpoint string, limit int64) ([]byte, error) {
	url := "https://api.github.com/repositories/" + c.Repository + "/releases/" + endpoint
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("User-Agent", "runs/"+c.Version)
	req.Header.Set("X-GitHub-Api-Version", "2022-11-28")
	if endpoint == "latest" {
		req.Header.Set("Cache-Control", "no-cache")
		req.Header.Set("Accept", "application/vnd.github+json")
	} else {
		req.Header.Set("Accept", "application/octet-stream")
	}
	client := http.Client{Transport: c.transport, CheckRedirect: redirect}
	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("GitHub HTTP %d", resp.StatusCode)
	}
	if resp.ContentLength > limit {
		return nil, ErrInvalid
	}
	b, err := io.ReadAll(io.LimitReader(resp.Body, limit+1))
	if err != nil {
		return nil, err
	}
	if int64(len(b)) > limit {
		return nil, ErrInvalid
	}
	return b, nil
}

func (c Client) download(ctx context.Context, assets []asset, name string, limit int64) ([]byte, error) {
	var item asset
	for _, a := range assets {
		if a.Name != name {
			continue
		}
		if item.ID != 0 || a.ID <= 0 || a.Size < 1 || a.Size > limit || a.State != "uploaded" {
			return nil, ErrInvalid
		}
		item = a
	}
	if item.ID == 0 {
		return nil, ErrInvalid
	}
	b, err := c.get(ctx, fmt.Sprintf("assets/%d", item.ID), item.Size)
	if err != nil {
		return nil, err
	}
	if int64(len(b)) != item.Size || fmt.Sprintf("sha256:%x", sha256.Sum256(b)) != item.Digest {
		return nil, ErrInvalid
	}
	return b, nil
}

type Offer struct {
	Version string
	assets  []asset
}

func (c Client) Latest(ctx context.Context) (*Update, error) {
	offer, err := c.Check(ctx)
	if err != nil || offer == nil {
		return nil, err
	}
	return c.Download(ctx, offer)
}

func (c Client) Check(ctx context.Context) (*Offer, error) {
	current, err := Parse(c.Version)
	if err != nil || !c.Enabled() {
		return nil, ErrInvalid
	}
	ctx, cancel := context.WithTimeout(ctx, 15*time.Second)
	defer cancel()
	raw, err := c.get(ctx, "latest", 1<<20)
	if err != nil {
		return nil, err
	}
	var meta metadata
	if json.Unmarshal(raw, &meta) != nil || meta.Prerelease || meta.Draft || !strings.HasPrefix(meta.Tag, "v") {
		return nil, ErrInvalid
	}
	version := strings.TrimPrefix(meta.Tag, "v")
	next, err := Parse(version)
	if err != nil {
		return nil, err
	}
	if slices.Compare(next[:], current[:]) <= 0 {
		return nil, nil
	}
	return &Offer{Version: version, assets: meta.Assets}, nil
}

func (c Client) Download(ctx context.Context, offer *Offer) (*Update, error) {
	if offer == nil || !c.Enabled() {
		return nil, ErrInvalid
	}
	version := offer.Version
	ctx, cancel := context.WithTimeout(ctx, 90*time.Second)
	defer cancel()
	sig, err := c.download(ctx, offer.assets, Signature, ed25519.SignatureSize)
	if err != nil {
		return nil, err
	}
	binary, err := c.download(ctx, offer.assets, Asset, MaxSize)
	if err != nil {
		return nil, err
	}
	if err := Verify(c.PublicKey, c.Repository, version, binary, sig); err != nil {
		return nil, err
	}
	return &Update{Version: version, Binary: binary, Signature: sig}, nil
}
