package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"unsafe"

	"golang.org/x/sys/windows"
)

var user32 = windows.NewLazySystemDLL("user32.dll")
var getWindow = user32.NewProc("GetWindow")
var titleLength = user32.NewProc("GetWindowTextLengthW")
var postMessage = user32.NewProc("PostMessageW")
var processCritical = windows.NewLazySystemDLL("kernel32.dll").NewProc("IsProcessCritical")

type windowMap map[uint32]uintptr

var collectWindow = windows.NewCallback(func(hwnd windows.HWND, param unsafe.Pointer) uintptr {
	if !windows.IsWindowVisible(hwnd) {
		return 1
	}
	var pid uint32
	if _, err := windows.GetWindowThreadProcessId(hwnd, &pid); err != nil {
		return 1
	}
	owner, _, _ := getWindow.Call(uintptr(hwnd), 4)
	size, _, _ := titleLength.Call(uintptr(hwnd))
	handles := *(*windowMap)(param)
	if owner == 0 && size != 0 && handles[pid] == 0 {
		handles[pid] = uintptr(hwnd)
	}
	return 1
})

func visibleWindows() windowMap {
	handles := windowMap{}
	windows.EnumWindows(collectWindow, unsafe.Pointer(&handles))
	return handles
}

func ownedProcess(handle windows.Handle, pid uint32) bool {
	var a, b, critical uint32
	if windows.ProcessIdToSessionId(pid, &a) != nil || windows.ProcessIdToSessionId(uint32(os.Getpid()), &b) != nil || a != b || a == 0 {
		return false
	}
	if processCritical.Find() != nil {
		return false
	}
	ok, _, _ := processCritical.Call(uintptr(handle), uintptr(unsafe.Pointer(&critical)))
	if ok == 0 || critical != 0 {
		return false
	}
	var token windows.Token
	if windows.OpenProcessToken(handle, windows.TOKEN_QUERY, &token) != nil {
		return false
	}
	defer token.Close()
	if token.IsElevated() {
		return false
	}
	process, err := token.GetTokenUser()
	if err != nil {
		return false
	}
	current, err := windows.GetCurrentProcessToken().GetTokenUser()
	return err == nil && process.User.Sid.Equals(current.User.Sid)
}

func inspect(handle windows.Handle, pid uint32, window uintptr) Entry {
	e := Entry{Kind: "running", State: "running", Scope: "machine", pid: pid, Instances: 1}
	path := make([]uint16, 32768)
	count := uint32(len(path))
	if windows.QueryFullProcessImageName(handle, 0, &path[0], &count) != nil {
		return e
	}
	e.Path = windows.UTF16ToString(path[:count])
	var created, exit, kernel, user windows.Filetime
	if windows.GetProcessTimes(handle, &created, &exit, &kernel, &user) != nil || !ownedProcess(handle, pid) {
		return e
	}
	e.created = created.Nanoseconds()
	e.Scope = "user"
	e.window = window
	return e
}

func (s *Scan) running() {
	snapshot, err := windows.CreateToolhelp32Snapshot(windows.TH32CS_SNAPPROCESS, 0)
	if err != nil {
		s.warn("running")
		return
	}
	defer windows.CloseHandle(snapshot)
	p := windows.ProcessEntry32{Size: uint32(unsafe.Sizeof(windows.ProcessEntry32{}))}
	handles := visibleWindows()
	groups := make(map[string]Entry)
	for err = windows.Process32First(snapshot, &p); err == nil; err = windows.Process32Next(snapshot, &p) {
		pid := p.ProcessID
		if pid == 0 || pid == uint32(os.Getpid()) {
			continue
		}
		name := windows.UTF16ToString(p.ExeFile[:])
		e := Entry{Kind: "running", State: "running", Scope: "machine", pid: pid, Instances: 1}
		h, openErr := windows.OpenProcess(windows.PROCESS_QUERY_LIMITED_INFORMATION, false, pid)
		if openErr == nil {
			e = inspect(h, pid, handles[pid])
			windows.CloseHandle(h)
		}
		e.Key = name
		e.Name = strings.TrimSuffix(name, filepath.Ext(name))
		k := digest(e.Scope, strings.ToLower(e.Path), strings.ToLower(name))
		if other, ok := groups[k]; ok {
			if other.window != 0 || e.window == 0 {
				other.Instances++
				e = other
			} else {
				e.Instances += other.Instances
			}
		}
		groups[k] = e
	}
	if err != windows.ERROR_NO_MORE_FILES {
		s.warn("running")
	}
	for _, e := range groups {
		e.Location = fmt.Sprintf("PID %d", e.pid)
		e.finish()
		s.Entries = append(s.Entries, e)
	}
}

func closeWindow(old Entry) string {
	if old.Access != "closable" || old.Kind != "running" || old.window == 0 {
		return "locked"
	}
	h, err := windows.OpenProcess(windows.PROCESS_QUERY_LIMITED_INFORMATION, false, old.pid)
	if err != nil {
		return "stale"
	}
	defer windows.CloseHandle(h)
	now := inspect(h, old.pid, visibleWindows()[old.pid])
	if now.window != old.window || old.created != now.created || old.Path != now.Path || recognized(now.Path) == "" || !trusted(now.Path) {
		return "stale"
	}
	var pid uint32
	if _, err := windows.GetWindowThreadProcessId(windows.HWND(now.window), &pid); err != nil || pid != old.pid {
		return "stale"
	}
	ok, _, _ := postMessage.Call(now.window, 0x0010, 0, 0)
	if ok == 0 {
		return "blocked"
	}
	return "requested"
}
