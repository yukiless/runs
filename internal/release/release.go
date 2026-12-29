package release

import (
	"crypto/ed25519"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"strconv"
	"strings"
)

const (
	Asset     = "runs.exe"
	Signature = Asset + ".sig"
	MaxSize   = 32 << 20
)

var ErrInvalid = errors.New("invalid runs release")

func ValidID(id string) bool {
	n, err := strconv.ParseUint(id, 10, 63)
	return err == nil && n > 0 && strconv.FormatUint(n, 10) == id
}

func Parse(v string) ([3]int, error) {
	var result [3]int
	parts := strings.Split(v, ".")
	if len(parts) != 3 {
		return result, ErrInvalid
	}
	for i, p := range parts {
		n, err := strconv.ParseUint(p, 10, 16)
		if err != nil || strconv.FormatUint(n, 10) != p {
			return result, ErrInvalid
		}
		result[i] = int(n)
	}
	return result, nil
}

func Message(repo, version string, binary []byte) ([]byte, error) {
	if _, err := Parse(version); err != nil || !ValidID(repo) || len(binary) < 2 || len(binary) > MaxSize || string(binary[:2]) != "MZ" {
		return nil, ErrInvalid
	}
	return fmt.Appendf(nil, "runs/windows-amd64\n%s\n%s\n%x\n", repo, version, sha256.Sum256(binary)), nil
}

func Verify(key, repo, version string, binary, signature []byte) error {
	pub, err := hex.DecodeString(key)
	if err != nil || len(pub) != ed25519.PublicKeySize {
		return ErrInvalid
	}
	msg, err := Message(repo, version, binary)
	if err != nil || !ed25519.Verify(pub, msg, signature) {
		return ErrInvalid
	}
	return nil
}
