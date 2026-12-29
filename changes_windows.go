package main

import (
	"errors"
	"time"

	"golang.org/x/sys/windows/registry"
)

type approvalKey struct {
	bucket string
	name   string
}

func (k approvalKey) read() ([]byte, error) {
	return readApproval(registry.CURRENT_USER, k.bucket, k.name)
}

func (k approvalKey) write(data []byte) error {
	if (k.bucket != "Run" && k.bucket != "StartupFolder") || k.name == "" || approvalState(data) == "unknown" {
		return errors.New("locked")
	}
	key, _, err := registry.CreateKey(registry.CURRENT_USER, approvalBase+k.bucket, registry.SET_VALUE)
	if err != nil {
		return err
	}
	defer key.Close()
	if data == nil {
		return key.DeleteValue(k.name)
	}
	return key.SetBinaryValue(k.name, data)
}

func (a *app) update(id, desired string) string {
	for i, e := range a.scan.Entries {
		if e.ID != id {
			continue
		}
		if e.Access == "closable" && desired == "close" && a.section == "running" {
			result := closeWindow(e)
			if result == "requested" {
				time.Sleep(400 * time.Millisecond)
			}
			return result
		}
		if a.section != "logon" || e.Access != "editable" || a.storageError {
			return "locked"
		}
		var latest Scan
		withCOM(func(ok bool) { latest.logon(ok, &e) })
		for _, fresh := range latest.Entries {
			if fresh.ID != id {
				continue
			}
			change, err := plan(e, fresh, a.settings, desired, time.Now())
			if err != nil {
				return "stale"
			}
			result := commitChange(change, approvalKey{fresh.source, fresh.Key}, &a.settings, a.save)
			if result == "changed" {
				fresh.approval = change.After
				fresh.State = change.State
				a.scan.Entries[i] = fresh
			}
			return result
		}
		return "stale"
	}
	return "stale"
}
