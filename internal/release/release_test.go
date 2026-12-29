package release

import (
	"bytes"
	"context"
	"crypto/ed25519"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"testing"
)

type transportFunc func(*http.Request) (*http.Response, error)

func (f transportFunc) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }

func signed(t *testing.T) (Client, *Update) {
	t.Helper()
	public, private, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	c := Client{Repository: "42", PublicKey: hex.EncodeToString(public), Version: "1.2.9"}
	u := &Update{Version: "1.2.10", Binary: []byte("MZtest binary")}
	msg, err := Message(c.Repository, u.Version, u.Binary)
	if err != nil {
		t.Fatal(err)
	}
	u.Signature = ed25519.Sign(private, msg)
	return c, u
}

func fileAsset(id int64, name string, b []byte) asset {
	return asset{ID: id, Name: name, State: "uploaded", Digest: fmt.Sprintf("sha256:%x", sha256.Sum256(b)), Size: int64(len(b))}
}

func TestLatest(t *testing.T) {
	for _, name := range []string{"valid", "same", "older", "wrongRepo", "wrongKey", "mismatch", "extraBytes", "otherVersion", "fakeSignature", "badDigest", "draft", "prerelease", "oversize", "duplicate", "missing", "badVersion", "httpError", "unknownRepo", "badRedirect"} {
		t.Run(name, func(t *testing.T) {
			c, u := signed(t)
			m := metadata{Tag: "v" + u.Version, Assets: []asset{fileAsset(1, Asset, u.Binary), fileAsset(2, Signature, u.Signature)}}
			switch name {
			case "same":
				m.Tag = "v1.2.9"
			case "older":
				m.Tag = "v1.1.123"
			case "wrongRepo":
				c.Repository = "99"
			case "wrongKey":
				c.PublicKey = hex.EncodeToString(make([]byte, ed25519.PublicKeySize))
			case "mismatch":
				u.Binary[2] ^= 1
				m.Assets[0] = fileAsset(1, Asset, u.Binary)
			case "extraBytes":
				u.Binary = append(u.Binary, 0)
			case "otherVersion":
				m.Tag = "v2.0.0"
			case "fakeSignature":
				u.Signature[3] ^= 1
				m.Assets[1] = fileAsset(2, Signature, u.Signature)
			case "badDigest":
				m.Assets[0].Digest = "sha256:1234"
			case "draft":
				m.Draft = true
			case "prerelease":
				m.Prerelease = true
			case "oversize":
				m.Assets[0].Size = MaxSize + 1
			case "duplicate":
				m.Assets = append(m.Assets, m.Assets[1])
			case "missing":
				m.Assets = m.Assets[:1]
			case "badVersion":
				m.Tag = "v1.2.33-rc.1"
			case "unknownRepo":
				c.Repository = "../example"
			}
			calls := 0
			c.transport = transportFunc(func(r *http.Request) (*http.Response, error) {
				calls++
				if r.Method != "GET" || r.URL.Scheme != "https" || r.Header.Get("Authorization") != "" {
					t.Fatal("unexpected request")
				}
				resp := &http.Response{StatusCode: 200, Header: http.Header{}, ContentLength: -1}
				base := "https://api.github.com/repositories/" + c.Repository + "/releases/"
				var body []byte
				switch r.URL.String() {
				case base + "latest":
					body, _ = json.Marshal(m)
					if name == "httpError" {
						resp.StatusCode = 404
					}
				case base + "assets/1":
					resp.StatusCode = 302
					resp.Header.Set("Location", "https://release-assets.githubusercontent.com/test")
					if name == "badRedirect" {
						resp.Header.Set("Location", "https://example.org/fake")
					}
				case "https://release-assets.githubusercontent.com/test":
					body = u.Binary
				case base + "assets/2":
					body = u.Signature
				default:
					t.Fatal(r.URL)
				}
				resp.Body = io.NopCloser(bytes.NewReader(body))
				return resp, nil
			})
			if name == "valid" {
				offer, err := c.Check(context.Background())
				if err != nil || offer == nil || offer.Version != u.Version || calls != 1 {
					t.Fatal("check must only read metadata")
				}
				update, err := c.Download(context.Background(), offer)
				if err != nil || update == nil || !bytes.Equal(update.Binary, u.Binary) {
					t.Fatal("approved update failed", err)
				}
			}
			got, err := c.Latest(context.Background())
			switch name {
			case "valid":
				if err != nil || got == nil || got.Version != u.Version || !bytes.Equal(got.Binary, u.Binary) {
					t.Fatal("valid update refused", err)
				}
			case "older", "same":
				if err != nil || got != nil || calls != 1 {
					t.Fatal("unexpected downgrade")
				}
			default:
				if err == nil || got != nil {
					t.Fatal("accepted invalid update")
				}
			}
		})
	}
}

func TestInstall(t *testing.T) {
	for _, name := range []string{"valid", "tampered", "lostTarget", "collision", "rollbackVersion", "badKey"} {
		t.Run(name, func(t *testing.T) {
			c, u := signed(t)
			path := filepath.Join(t.TempDir(), Asset)
			prior := []byte("original")
			if err := os.WriteFile(path, prior, 0700); err != nil {
				t.Fatal(err)
			}
			original, err := os.Lstat(path)
			if err != nil {
				t.Fatal(err)
			}
			switch name {
			case "tampered":
				u.Binary[2] ^= 1
			case "lostTarget":
				prior = []byte("other file")
				if err = os.WriteFile(path, prior, 0700); err != nil {
					t.Fatal(err)
				}
			case "collision":
				if err = os.WriteFile(path+".previous", []byte("unrelated"), 0600); err != nil {
					t.Fatal(err)
				}
			case "rollbackVersion":
				c.Version = "1.3.1"
			case "badKey":
				c.PublicKey = ""
			}
			err = c.Install(path, original, u)
			data, readErr := os.ReadFile(path)
			if readErr != nil {
				t.Fatal(readErr)
			}
			backup, backupErr := os.ReadFile(path + ".previous")
			if name == "valid" {
				if err != nil || backupErr != nil || !bytes.Equal(data, u.Binary) || !bytes.Equal(backup, prior) {
					t.Fatal(err, backupErr)
				}
			} else {
				if err == nil || !bytes.Equal(data, prior) {
					t.Fatal("unsafe overwrite")
				}
				if name == "collision" && string(backup) != "unrelated" {
					t.Fatal("unrelated backup overwritten")
				}
				if name != "collision" && !errors.Is(backupErr, os.ErrNotExist) {
					t.Fatal("unexpected backup")
				}
			}
			staged, _ := filepath.Glob(filepath.Join(filepath.Dir(path), ".runs-*.tmp"))
			if len(staged) > 0 {
				t.Fatal(staged)
			}
		})
	}
}

func TestVersions(t *testing.T) {
	for _, bad := range []string{"", "-1.0.2", "1", "1.1", "1.2.3.4", "0x1.0.0", "v1.0.0", "1.01.0", "1.0.65536", "1.0.4\n", "../2.0.0", "1.2.3-beta"} {
		if _, err := Parse(bad); err == nil {
			t.Fatal(bad)
		}
	}
	if (Client{}).Enabled() {
		t.Fatal("unconfigured client")
	}
}
