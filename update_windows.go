package main

import (
	"context"
	"encoding/json"
	"errors"
	"os"
	"runs/internal/release"
	"sync/atomic"
)

type updater struct {
	path      string
	original  os.FileInfo
	busy      atomic.Bool
	installed atomic.Bool
}

func (u *updater) init() {
	u.path, _ = os.Executable()
	u.original, _ = os.Lstat(u.path)
}

func (a *app) checkRelease() bool {
	u := &a.updater
	client := updateClient()
	if !client.Enabled() || u.installed.Load() || !u.busy.CompareAndSwap(false, true) {
		return false
	}
	go func() {
		update, err := client.Latest(context.Background())
		a.view.Dispatch(func() {
			defer u.busy.Store(false)
			status, version := "currentRelease", ""
			switch {
			case errors.Is(err, release.ErrInvalid):
				status = "invalidRelease"
			case err != nil:
				status = "unavailableRelease"
			case update != nil:
				if err = client.Install(u.path, u.original, update); err == nil {
					u.installed.Store(true)
					status, version = "installedRelease", update.Version
				} else if errors.Is(err, release.ErrInvalid) {
					status = "invalidRelease"
				} else {
					status = "writeRelease"
				}
			}
			data, _ := json.Marshal(map[string]string{"status": status, "version": version})
			a.view.Eval("window.receiveRelease(" + string(data) + ")")
		})
	}()
	return true
}
