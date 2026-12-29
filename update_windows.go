package main

import (
	"context"
	"encoding/json"
	"errors"
	"os"
	"os/exec"
	"runs/internal/release"
	"sync/atomic"
)

type updater struct {
	path      string
	original  os.FileInfo
	busy      atomic.Bool
	installed atomic.Bool
	offer     *release.Offer
	restart   bool
	signature []byte
	version   string
}

func (u *updater) init() {
	u.path, _ = os.Executable()
	u.original, _ = os.Lstat(u.path)
}

func (u *updater) reopen() {
	client := updateClient()
	data, err := os.ReadFile(u.path)
	if err != nil || release.Verify(client.PublicKey, client.Repository, u.version, data, u.signature) != nil || exec.Command(u.path).Start() != nil {
		alert("Could not restart runs. Open the updated app manually.")
	}
}

func (a *app) requestRelease(install bool, version string) bool {
	u := &a.updater
	client := updateClient()
	if !client.Enabled() || u.installed.Load() || !u.busy.CompareAndSwap(false, true) {
		return false
	}
	offer := u.offer
	if install && (offer == nil || version != offer.Version) {
		u.busy.Store(false)
		return false
	}
	u.offer = nil
	go func() {
		var err error
		var update *release.Update
		if install {
			update, err = client.Download(context.Background(), offer)
		} else {
			offer, err = client.Check(context.Background())
		}
		a.view.Dispatch(func() {
			status, version := "currentRelease", ""
			switch {
			case errors.Is(err, release.ErrInvalid):
				status = "invalidRelease"
			case err != nil:
				status = "unavailableRelease"
			case update != nil:
				if err = client.Install(u.path, u.original, update); err == nil {
					u.signature, u.version = update.Signature, update.Version
					u.installed.Store(true)
					status, version = "installedRelease", update.Version
				} else if errors.Is(err, release.ErrInvalid) {
					status = "invalidRelease"
				} else {
					status = "writeRelease"
				}
			case offer != nil:
				u.offer = offer
				status, version = "availableRelease", offer.Version
			}
			data, _ := json.Marshal(map[string]string{"status": status, "version": version})
			u.busy.Store(false)
			a.view.Eval("window.receiveRelease(" + string(data) + ")")
		})
	}()
	return true
}
