package release

import (
	"bytes"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
)

func TestRunningUpdate(t *testing.T) {
	if os.Getenv("RUNS_UPDATE_CHILD") == "1" {
		_, _ = os.Stdout.WriteString("ready\n")
		var stop [1]byte
		_, _ = os.Stdin.Read(stop[:])
		return
	}
	path := filepath.Join(t.TempDir(), Asset)
	exe, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	original, err := os.ReadFile(exe)
	if err != nil {
		t.Fatal(err)
	}
	if err = os.WriteFile(path, original, 0700); err != nil {
		t.Fatal(err)
	}
	info, err := os.Lstat(path)
	if err != nil {
		t.Fatal(err)
	}
	child := exec.Command(path, "-test.run=^TestRunningUpdate$")
	child.Env = append(os.Environ(), "RUNS_UPDATE_CHILD=1")
	in, err := child.StdinPipe()
	if err != nil {
		t.Fatal(err)
	}
	out, err := child.StdoutPipe()
	if err != nil {
		t.Fatal(err)
	}
	if err = child.Start(); err != nil {
		t.Fatal(err)
	}
	defer func() {
		in.Close()
		if err := child.Wait(); err != nil {
			t.Error(err)
		}
	}()
	var ready [6]byte
	if _, err = io.ReadFull(out, ready[:]); err != nil || string(ready[:]) != "ready\n" {
		t.Fatal(err)
	}
	c, u := signed(t)
	if err = c.Install(path, info, u); err != nil {
		t.Fatal(err)
	}
	backup, err := os.ReadFile(path + ".previous")
	if err != nil || !bytes.Equal(backup, original) {
		t.Fatal("lost previous binary", err)
	}
}
