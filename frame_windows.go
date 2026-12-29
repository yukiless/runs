package main

import "unsafe"

const (
	gwlStyle        = ^uintptr(15)
	wsCaption       = 0x00c00000
	wsPopup         = 0x80000000
	swpNoSize       = 0x0001
	swpNoMove       = 0x0002
	swpNoZOrder     = 0x0004
	swpNoActivate   = 0x0010
	swpFrameChanged = 0x0020
	wmNCLButtonDown = 0x00a1
	htCaption       = 2
	wmSysCommand    = 0x0112
	scMaximize      = 0xf030
	scRestore       = 0xf120
)

var (
	windowStyle    = user32.NewProc("GetWindowLongW")
	setWindowStyle = user32.NewProc("SetWindowLongW")
	setWindowPos   = user32.NewProc("SetWindowPos")
	releaseCapture = user32.NewProc("ReleaseCapture")
	getCursorPos   = user32.NewProc("GetCursorPos")
	isZoomed       = user32.NewProc("IsZoomed")
)

func removeCaption(hwnd uintptr) bool {
	style, _, _ := windowStyle.Call(hwnd, gwlStyle)
	if style == 0 {
		return false
	}
	previous, _, _ := setWindowStyle.Call(hwnd, gwlStyle, (style&^wsCaption)|wsPopup)
	if previous == 0 {
		return false
	}
	const flags = swpNoMove | swpNoSize | swpNoZOrder | swpNoActivate | swpFrameChanged
	updated, _, _ := setWindowPos.Call(hwnd, 0, 0, 0, 0, 0, flags)
	actual, _, _ := windowStyle.Call(hwnd, gwlStyle)
	return updated != 0 && actual&wsCaption == 0 && actual&wsPopup != 0
}

func moveWindow(hwnd uintptr) {
	var cursor struct{ x, y int32 }
	if ok, _, _ := getCursorPos.Call(uintptr(unsafe.Pointer(&cursor))); ok == 0 {
		return
	}
	point := uintptr(uint16(cursor.x)) | uintptr(uint16(cursor.y))<<16
	releaseCapture.Call()
	postMessage.Call(hwnd, wmNCLButtonDown, htCaption, point)
}

func toggleMaximize(hwnd uintptr) {
	command := uintptr(scMaximize)
	if maximized, _, _ := isZoomed.Call(hwnd); maximized != 0 {
		command = scRestore
	}
	postMessage.Call(hwnd, wmSysCommand, command, 0)
}

func (a *app) windowAction(cmd string) bool {
	switch cmd {
	case "minimize":
		a.view.Dispatch(a.tray.minimize)
	case "exit":
		a.view.Dispatch(a.view.Destroy)
	case "drag":
		a.view.Dispatch(func() { moveWindow(uintptr(a.view.Window())) })
	case "maximize":
		a.view.Dispatch(func() { toggleMaximize(uintptr(a.view.Window())) })
	default:
		return false
	}
	return true
}
