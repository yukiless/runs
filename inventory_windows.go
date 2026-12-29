package main

import (
	"errors"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"unsafe"

	"github.com/go-ole/go-ole"
	"github.com/go-ole/go-ole/oleutil"
	"golang.org/x/sys/windows"
	"golang.org/x/sys/windows/registry"
)

const runBase = `Software\Microsoft\Windows\CurrentVersion\`
const approvalBase = runBase + `Explorer\StartupApproved\`
const servicesRoot = `SYSTEM\CurrentControlSet\Services`

var windowsDir, _ = windows.GetSystemWindowsDirectory()

func withCOM(f func(bool)) {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	err := ole.CoInitializeEx(0, ole.COINIT_APARTMENTTHREADED)
	if ce, ok := err.(*ole.OleError); ok && ce.Code() == 1 {
		err = nil
	}
	if err == nil {
		defer ole.CoUninitialize()
	}
	f(err == nil)
}

func local(path string) bool {
	if len(path) < 3 || path[1:3] != `:\` || strings.Contains(path[2:], ":") {
		return false
	}
	p, err := windows.UTF16PtrFromString(path[:3])
	return err == nil && windows.GetDriveType(p) == windows.DRIVE_FIXED
}

func trusted(path string) bool {
	if !local(path) || !strings.EqualFold(filepath.Ext(path), ".exe") {
		return false
	}
	real, err := filepath.EvalSymlinks(path)
	if err != nil || !strings.EqualFold(real, path) || windowsDir == "" || strings.HasPrefix(strings.ToLower(real), strings.ToLower(windowsDir)+`\`) {
		return false
	}
	name, err := windows.UTF16PtrFromString(real)
	if err != nil {
		return false
	}
	file := windows.WinTrustFileInfo{Size: uint32(unsafe.Sizeof(windows.WinTrustFileInfo{})), FilePath: name}
	data := windows.WinTrustData{
		Size: uint32(unsafe.Sizeof(windows.WinTrustData{})), UIChoice: windows.WTD_UI_NONE, RevocationChecks: windows.WTD_REVOKE_NONE,
		UnionChoice: windows.WTD_CHOICE_FILE, StateAction: windows.WTD_STATEACTION_VERIFY,
		FileOrCatalogOrBlobOrSgnrOrCert: unsafe.Pointer(&file), ProvFlags: windows.WTD_CACHE_ONLY_URL_RETRIEVAL,
	}
	err = windows.WinVerifyTrustEx(windows.InvalidHWND, &windows.WINTRUST_ACTION_GENERIC_VERIFY_V2, &data)
	data.StateAction = windows.WTD_STATEACTION_CLOSE
	windows.WinVerifyTrustEx(windows.InvalidHWND, &windows.WINTRUST_ACTION_GENERIC_VERIFY_V2, &data)
	return err == nil
}

func expanded(path string) string {
	if strings.Contains(path, "%") {
		if s, err := registry.ExpandString(path); err == nil {
			path = s
		}
	}
	if strings.HasPrefix(strings.ToLower(path), `\systemroot\`) {
		path = filepath.Join(windowsDir, path[len(`\SystemRoot\`):])
	}
	if strings.HasPrefix(strings.ToLower(path), `system32\`) {
		path = filepath.Join(windowsDir, path)
	}
	return path
}

func (e *Entry) finish() {
	e.ID = digest(e.Kind, e.Scope, e.Location, e.Key)
	if e.Kind == "running" || e.Kind == "logon" {
		e.App = recognized(e.Path)
		if e.App != "" && hazard(*e) == "" {
			e.Name = e.App
		}
		if e.Path != "" {
			e.Sub = filepath.Base(e.Path)
		}
	}
	if e.Name == "" {
		e.Name = e.Key
	}
	if (e.Sub == "" || strings.EqualFold(e.Sub, e.Name)) && e.Name != e.Key {
		e.Sub = e.Key
	}
	if e.Sub == e.Name {
		e.Sub = ""
	}
	check := e.App != "" && e.Scope == "user" && hazard(*e) == "" && (e.Kind == "logon" || e.window != 0)
	classify(e, check && trusted(e.Path))
}

func readApproval(root registry.Key, bucket, name string) ([]byte, error) {
	key, err := registry.OpenKey(root, approvalBase+bucket, registry.QUERY_VALUE)
	if errors.Is(err, registry.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	defer key.Close()
	b, _, err := key.GetBinaryValue(name)
	if errors.Is(err, registry.ErrNotExist) {
		return nil, nil
	}
	if err != nil || len(b) == 0 {
		return []byte{}, errors.New("unsupported")
	}
	return b, nil
}

func (s *Scan) addLogon(e Entry, root registry.Key, raw string) {
	e.Kind = "logon"
	e.State = "pending"
	if e.source != "RunOnce" && e.source != "RunOnce32" {
		var err error
		e.approval, err = readApproval(root, e.source, e.Key)
		e.State = approvalState(e.approval)
		if err != nil {
			e.State = "unknown"
		}
	}
	e.fingerprint = digest(raw, e.Path)
	e.finish()
	s.Entries = append(s.Entries, e)
}

func (s *Scan) registryEntries(root registry.Key, scope, label, bucket string, view uint32, only string) {
	branch := runBase + strings.TrimSuffix(bucket, "32")
	k, err := registry.OpenKey(root, branch, registry.QUERY_VALUE|view)
	if errors.Is(err, registry.ErrNotExist) {
		return
	}
	if err != nil {
		s.warn("logon")
		return
	}
	defer k.Close()
	names := []string{only}
	if only == "" {
		names, err = k.ReadValueNames(-1)
		if err != nil {
			s.warn("logon")
			return
		}
	}
	for _, name := range names {
		if name == "" {
			continue
		}
		raw, _, err := k.GetStringValue(name)
		if err != nil {
			s.warn("logon")
			continue
		}
		e := Entry{
			Name: name, Key: name, Scope: scope, source: bucket,
			Location: label + `\` + branch, Path: executable(expanded(raw)),
		}
		s.addLogon(e, root, raw)
	}
}

func shortcutTarget(shell *ole.IDispatch, path string) string {
	if shell == nil {
		return ""
	}
	v, err := oleutil.CallMethod(shell, "CreateShortcut", path)
	if err != nil || v == nil {
		return ""
	}
	defer v.Clear()
	return propString(v.ToIDispatch(), "TargetPath")
}

func (s *Scan) folderEntries(shell *ole.IDispatch, folder *windows.KNOWNFOLDERID, root registry.Key, scope, only string) {
	dir, err := windows.KnownFolderPath(folder, 0)
	if err != nil || !local(dir) {
		s.warn("logon")
		return
	}
	items, err := os.ReadDir(dir)
	if os.IsNotExist(err) {
		return
	}
	if err != nil {
		s.warn("logon")
		return
	}
	for _, item := range items {
		name := item.Name()
		if only != "" && only != name {
			continue
		}
		if item.IsDir() || strings.EqualFold(name, "desktop.ini") || item.Type()&os.ModeSymlink != 0 {
			continue
		}
		path := filepath.Join(dir, name)
		raw := path
		if strings.EqualFold(filepath.Ext(name), ".lnk") {
			info, err := item.Info()
			if err != nil || info.Size() > 1<<20 {
				s.warn("logon")
				continue
			}
			bytes, err := os.ReadFile(path)
			if err != nil {
				s.warn("logon")
				continue
			}
			raw = digest(string(bytes))
			path = expanded(shortcutTarget(shell, path))
		}
		s.addLogon(Entry{
			Name: strings.TrimSuffix(name, filepath.Ext(name)), Key: name,
			Scope: scope, source: "StartupFolder", Location: dir, Path: path,
		}, root, raw)
	}
}

func (s *Scan) logon(com bool, target *Entry) {
	name := ""
	if target != nil {
		name = target.Key
	}
	if target == nil || target.source == "Run" {
		s.registryEntries(registry.CURRENT_USER, "user", "HKCU", "Run", 0, name)
		if target != nil {
			return
		}
	}
	if target == nil {
		s.registryEntries(registry.CURRENT_USER, "user", "HKCU", "RunOnce", 0, "")
		s.registryEntries(registry.LOCAL_MACHINE, "machine", "HKLM", "Run", registry.WOW64_64KEY, "")
		s.registryEntries(registry.LOCAL_MACHINE, "machine", "HKLM", "RunOnce", registry.WOW64_64KEY, "")
		s.registryEntries(registry.LOCAL_MACHINE, "machine", "HKLM (32-bit)", "Run32", registry.WOW64_32KEY, "")
		s.registryEntries(registry.LOCAL_MACHINE, "machine", "HKLM (32-bit)", "RunOnce32", registry.WOW64_32KEY, "")
	} else if target.source != "StartupFolder" {
		return
	}
	var shell *ole.IDispatch
	if com {
		shell = automation("WScript.Shell")
	}
	if shell != nil {
		defer shell.Release()
	}
	s.folderEntries(shell, windows.FOLDERID_Startup, registry.CURRENT_USER, "user", name)
	if target == nil {
		s.folderEntries(shell, windows.FOLDERID_CommonStartup, registry.LOCAL_MACHINE, "machine", "")
	}
}

func (s *Scan) services(section string) {
	root, err := registry.OpenKey(registry.LOCAL_MACHINE, servicesRoot, registry.ENUMERATE_SUB_KEYS)
	if err != nil {
		s.warn("services")
		return
	}
	defer root.Close()
	names, err := root.ReadSubKeyNames(-1)
	if err != nil {
		s.warn("services")
		return
	}
	for _, name := range names {
		k, err := registry.OpenKey(root, name, registry.QUERY_VALUE)
		if err != nil {
			s.warn("services")
			continue
		}
		typ, _, te := k.GetIntegerValue("Type")
		start, _, se := k.GetIntegerValue("Start")
		title, _, _ := k.GetStringValue("DisplayName")
		command, _, _ := k.GetStringValue("ImagePath")
		k.Close()
		if te != nil || se != nil || typ&0x3f == 0 {
			continue
		}
		if title == "" || strings.HasPrefix(title, "@") {
			title = name
		}
		kind := "services"
		if typ&0xf != 0 {
			kind = "drivers"
		}
		if kind != section {
			continue
		}
		state := "unknown"
		if start <= 4 {
			state = []string{"boot", "system", "enabled", "manual", "disabled"}[start]
		}
		e := Entry{
			Name: title, Sub: name, Key: name, Kind: kind, Scope: "machine",
			Location: `HKLM\` + servicesRoot + `\` + name,
			Path:     executable(expanded(command)), State: state,
		}
		e.finish()
		s.Entries = append(s.Entries, e)
	}
}

func inventory(section string) Scan {
	s := Scan{Entries: []Entry{}, Issues: []string{}}
	switch section {
	case "logon":
		withCOM(func(ok bool) { s.logon(ok, nil) })
	case "services", "drivers":
		s.services(section)
	case "running":
		s.running()
	case "tasks":
		withCOM(func(ok bool) {
			if ok {
				s.tasks()
			} else {
				s.warn("tasks")
			}
		})
	}
	return s
}
