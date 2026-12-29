package main

import (
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"time"
)

type picture struct {
	URL    string
	Digest string
	MIME   string
	Size   int64
}

var gallery = func() map[string]picture {
	var result map[string]picture
	if err := json.Unmarshal([]byte(asset("gallery.json")), &result); err != nil {
		panic(err)
	}
	return result
}()

var artClient = http.Client{Timeout: 18 * time.Second, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}

func (p picture) read(r io.Reader) []byte {
	data, err := io.ReadAll(io.LimitReader(r, p.Size+1))
	if err != nil || int64(len(data)) != p.Size {
		return nil
	}
	digest := sha256.Sum256(data)
	if hex.EncodeToString(digest[:]) != p.Digest {
		return nil
	}
	return data
}

func (p picture) load(dir string) string {
	path := filepath.Join(dir, p.Digest)
	var data []byte
	if f, err := os.Open(path); err == nil {
		data = p.read(f)
		f.Close()
	}
	if data == nil {
		resp, err := artClient.Get(p.URL)
		if err != nil {
			return ""
		}
		defer resp.Body.Close()
		if resp.StatusCode != http.StatusOK {
			return ""
		}
		data = p.read(resp.Body)
		if data == nil {
			return ""
		}
		if os.MkdirAll(dir, 0700) == nil {
			if tmp, err := os.CreateTemp(dir, "art-"); err == nil {
				_, err = tmp.Write(data)
				if tmp.Close() == nil && err == nil {
					os.Rename(tmp.Name(), path)
				}
				os.Remove(tmp.Name())
			}
		}
	}
	return "data:" + p.MIME + ";base64," + base64.StdEncoding.EncodeToString(data)
}
