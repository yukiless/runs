package main

import (
	"unsafe"

	"golang.org/x/sys/windows"
)

const trayEvent = 0x8000 + 97

var (
	commonControls = windows.NewLazySystemDLL("comctl32.dll")
	setSubclass    = commonControls.NewProc("SetWindowSubclass")
	nextSubclass   = commonControls.NewProc("DefSubclassProc")
	notifyIcon     = windows.NewLazySystemDLL("shell32.dll").NewProc("Shell_NotifyIconW")
	showWindow     = user32.NewProc("ShowWindow")
	foreground     = user32.NewProc("SetForegroundWindow")
	taskbarCreated = messageID("TaskbarCreated")
	restoreRuns    = messageID("runs.StartupManager.Restore.1")
)

func messageID(name string) uintptr {
	id, _, _ := user32.NewProc("RegisterWindowMessageW").Call(uintptr(unsafe.Pointer(windows.StringToUTF16Ptr(name))))
	return id
}

type trayData struct {
	Size                uint32
	Window              uintptr
	ID, Flags, Callback uint32
	Icon                uintptr
	Tip                 [128]uint16
	State, Mask         uint32
	Info                [256]uint16
	Timeout             uint32
	Title               [64]uint16
	InfoFlags           uint32
	GUID                windows.GUID
	Balloon             uintptr
}

type tray struct {
	onRestore     func()
	data          trayData
	ready, hidden bool
	notify        func(uintptr, *trayData) bool
}

func notifyShell(action uintptr, data *trayData) bool {
	ok, _, _ := notifyIcon.Call(action, uintptr(unsafe.Pointer(data)))
	return ok != 0
}

func (t *tray) init(hwnd uintptr) {
	var module windows.Handle
	windows.GetModuleHandleEx(0, nil, &module)
	icon, _, _ := user32.NewProc("LoadIconW").Call(uintptr(module), 1)
	if icon == 0 {
		icon, _, _ = user32.NewProc("LoadIconW").Call(0, 32512)
	}
	t.data = trayData{Size: uint32(unsafe.Sizeof(t.data)), Window: hwnd, ID: 1, Flags: 7, Callback: trayEvent, Icon: icon}
	copy(t.data.Tip[:], windows.StringToUTF16("runs"))
	t.notify = notifyShell
	if setSubclass.Find() != nil || nextSubclass.Find() != nil {
		return
	}
	ok, _, _ := setSubclass.Call(hwnd, windows.NewCallback(t.proc), 1, 0)
	t.ready = ok != 0
}

func (t *tray) minimize() {
	if t.hidden {
		return
	}
	if !t.ready || taskbarCreated == 0 || !t.notify(0, &t.data) {
		showWindow.Call(t.data.Window, 6)
		return
	}
	t.hidden = true
	showWindow.Call(t.data.Window, 0)
}

func (t *tray) remove() {
	if t.hidden {
		t.hidden = false
		t.notify(2, &t.data)
	}
}

func (t *tray) restore() {
	t.remove()
	mode := uintptr(5)
	if minimized, _, _ := user32.NewProc("IsIconic").Call(t.data.Window); minimized != 0 {
		mode = 9
	}
	showWindow.Call(t.data.Window, mode)
	foreground.Call(t.data.Window)
	if t.onRestore != nil {
		t.onRestore()
	}
}

func (t *tray) proc(hwnd, msg, wp, lp, id, ref uintptr) uintptr {
	switch {
	case msg == trayEvent && wp == 1:
		if t.hidden && (lp == 0x202 || lp == 0x205) {
			t.restore()
		}
		return 0
	case msg != 0 && (msg == restoreRuns || msg == taskbarCreated && t.hidden):
		t.restore()
		return 0
	case msg == 2:
		t.remove()
	}
	result, _, _ := nextSubclass.Call(hwnd, msg, wp, lp)
	return result
}

func restoreExisting() bool {
	hwnd, _, _ := user32.NewProc("FindWindowW").Call(uintptr(unsafe.Pointer(windows.StringToUTF16Ptr("webview"))), uintptr(unsafe.Pointer(windows.StringToUTF16Ptr("runs"))))
	if hwnd == 0 || restoreRuns == 0 {
		return false
	}
	ok, _, _ := postMessage.Call(hwnd, restoreRuns, 0, 0)
	return ok != 0
}
