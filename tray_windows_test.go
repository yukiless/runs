package main

import (
	"golang.org/x/sys/windows"
	"runtime"
	"testing"
	"unsafe"
)

func TestTray(t *testing.T) {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	class := windows.StringToUTF16Ptr("STATIC")
	hwnd, _, err := user32.NewProc("CreateWindowExW").Call(0, uintptr(unsafe.Pointer(class)), 0, 0x00cf0000, 0, 0, 280, 200, 0, 0, 0, 0)
	if hwnd == 0 {
		t.Fatal(err)
	}
	defer user32.NewProc("DestroyWindow").Call(hwnd)
	var tr tray
	restored := 0
	tr.onRestore = func() { restored++ }
	tr.init(hwnd)
	if !tr.ready || tr.data.Icon == 0 || tr.data.Size != 976 || taskbarCreated == 0 {
		t.Fatal("invalid tray configuration", tr.data.Size)
	}
	visible := func() bool { v, _, _ := user32.NewProc("IsWindowVisible").Call(hwnd); return v != 0 }
	showWindow.Call(hwnd, 5)
	adds, deletes := 0, 0
	tr.notify = func(action uintptr, d *trayData) bool {
		if action == 0 {
			adds++
		} else if action == 2 {
			deletes++
		}
		return true
	}
	send := user32.NewProc("SendMessageW")
	tr.minimize()
	tr.minimize()
	if visible() || adds != 1 || !tr.hidden {
		t.Fatal("window still visible")
	}
	send.Call(hwnd, trayEvent, 1, 0x202)
	if !visible() || deletes != 1 || tr.hidden || restored != 1 {
		t.Fatal("restore failed")
	}
	tr.minimize()
	send.Call(hwnd, taskbarCreated, 0, 0)
	if !visible() || deletes != 2 || tr.hidden {
		t.Fatal("Explorer restart")
	}
	tr.notify = func(uintptr, *trayData) bool { return false }
	tr.minimize()
	if tr.hidden || !visible() {
		t.Fatal("failed tray icon left the app hidden")
	}
}
