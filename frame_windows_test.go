package main

import (
	"runtime"
	"testing"
	"unsafe"

	"golang.org/x/sys/windows"
)

func TestNativeFrame(t *testing.T) {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	class := windows.StringToUTF16Ptr("STATIC")
	const overlappedWindow = 0x00cf0000
	hwnd, _, err := user32.NewProc("CreateWindowExW").Call(0, uintptr(unsafe.Pointer(class)), 0, overlappedWindow, 0, 0, 600, 480, 0, 0, 0, 0)
	if hwnd == 0 {
		t.Fatal(err)
	}
	defer user32.NewProc("DestroyWindow").Call(hwnd)
	if !removeCaption(hwnd) {
		t.Fatal("failed to remove the native title bar")
	}
	style, _, _ := windowStyle.Call(hwnd, gwlStyle)
	if style&wsCaption != 0 {
		t.Fatal("native caption is still present")
	}
	const keep = overlappedWindow &^ wsCaption
	if style&keep != keep {
		t.Fatal("missing window controls")
	}
}
