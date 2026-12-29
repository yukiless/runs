package release

import (
	"debug/buildinfo"
	"errors"
	"os"
	"path/filepath"
	"slices"
)

func (c Client) Install(target string, original os.FileInfo, update *Update) error {
	if update == nil || original == nil || !original.Mode().IsRegular() {
		return ErrInvalid
	}
	current, err := Parse(c.Version)
	if err != nil {
		return err
	}
	next, err := Parse(update.Version)
	if err != nil || slices.Compare(next[:], current[:]) <= 0 {
		return ErrInvalid
	}
	if err = Verify(c.PublicKey, c.Repository, update.Version, update.Binary, update.Signature); err != nil {
		return err
	}
	file, err := os.CreateTemp(filepath.Dir(target), ".runs-*.tmp")
	if err != nil {
		return err
	}
	stage := file.Name()
	defer os.Remove(stage)
	if _, err = file.Write(update.Binary); err == nil {
		err = file.Sync()
	}
	closeErr := file.Close()
	if err != nil {
		return err
	}
	if closeErr != nil {
		return closeErr
	}
	data, err := os.ReadFile(stage)
	if err != nil {
		return err
	}
	if err = Verify(c.PublicKey, c.Repository, update.Version, data, update.Signature); err != nil {
		return err
	}
	info, err := os.Lstat(target)
	if err != nil {
		return err
	}
	if !info.Mode().IsRegular() || !os.SameFile(original, info) || original.Size() != info.Size() || !original.ModTime().Equal(info.ModTime()) {
		return ErrInvalid
	}
	backup := target + ".previous"
	if old, statErr := os.Lstat(backup); statErr == nil {
		if !old.Mode().IsRegular() {
			return os.ErrExist
		}
		build, readErr := buildinfo.ReadFile(backup)
		if readErr != nil || build.Path != "runs" {
			return os.ErrExist
		}
	} else if !os.IsNotExist(statErr) {
		return statErr
	}
	if err = os.Rename(target, backup); err != nil {
		return err
	}
	if err = os.Rename(stage, target); err != nil {
		return errors.Join(err, os.Rename(backup, target))
	}
	return nil
}
