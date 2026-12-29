package main

import (
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"os"
	"path/filepath"
	"runtime"
	"sync/atomic"
	"unsafe"

	webview "github.com/jchv/go-webview2"
	"github.com/jchv/go-webview2/webviewloader"
	"golang.org/x/sys/windows"
)

type app struct {
	tray         tray
	updater      updater
	view         webview.WebView
	token        string
	path         string
	settings     Settings
	storageError bool
	scan         Scan
	busy         atomic.Bool
	section      string
}

type report struct {
	Theme string `json:"theme"`
	Scan
	Result   string `json:"result"`
	Language string `json:"language"`
	Section  string `json:"section"`
}

func (a *app) save(s Settings) error { return storeSettings(a.path, s) }

func (a *app) refresh() string {
	a.scan = inventory(a.section)
	if a.section == "logon" && a.settings.Pending != nil {
		a.settings.reconcile(a.scan.Entries)
		if a.save(a.settings) != nil {
			return "saveError"
		}
	}
	return ""
}

func (a *app) perform(cmd, id, desired string) {
	result := ""
	switch cmd {
	case "notesSeen":
		if !a.storageError && a.settings.LastNotes != appVersion {
			updated := a.settings
			updated.LastNotes = appVersion
			if a.save(updated) == nil {
				a.settings = updated
			} else {
				result = "saveError"
			}
		}
	case "theme":
		if themeName(id) == id {
			next := a.settings
			next.Theme = id
			if a.storageError || a.save(next) != nil {
				result = "saveError"
			} else {
				a.settings = next
			}
		}
	case "language":
		if id == "ar" || id == "en" {
			a.settings.Language = id
			if a.storageError || a.save(a.settings) != nil {
				result = "saveError"
			}
		}
	case "scan":
		switch id {
		case "logon", "running", "tasks", "services", "drivers":
			a.section = id
		default:
			a.section = "logon"
		}
		result = a.refresh()
	case "update":
		result = a.update(id, desired)
		if result != "changed" {
			if err := a.refresh(); err != "" {
				result = err
			}
		}
	}
	if a.storageError {
		a.scan.warn("storage")
	}
	data, _ := json.Marshal(report{Theme: themeName(a.settings.Theme), Scan: a.scan, Result: result, Language: a.settings.Language, Section: a.section})
	a.view.Dispatch(func() {
		a.busy.Store(false)
		a.view.Eval("window.receive(" + string(data) + ")")
	})
}

func (a *app) request(token, cmd, id, desired string) bool {
	if token != a.token {
		return false
	}
	if cmd == "saveMotion" {
		return saveMotion(filepath.Join(filepath.Dir(a.path), "Motion"), id, desired)
	}
	if cmd == "motion" && motionKey(id) {
		go func() {
			src := sceneMedia(filepath.Join(filepath.Dir(a.path), "Motion"), id)
			args, _ := json.Marshal([]string{id, src})
			a.view.Dispatch(func() { a.view.Eval("window.receiveMotion(..." + string(args) + ")") })
		}()
		return true
	}
	if cmd == "art" {
		pic, ok := gallery[id]
		if !ok && !motionKey(id) {
			return false
		}
		go func() {
			var src string
			if ok {
				src = pic.load(filepath.Join(filepath.Dir(a.path), "Art"))
			} else {
				src = packedScene(id)
			}
			args, _ := json.Marshal([]string{id, src})
			a.view.Dispatch(func() { a.view.Eval("window.receiveArt(..." + string(args) + ")") })
		}()
		return true
	}
	if cmd == "checkRelease" {
		return a.requestRelease(false, "")
	}
	if cmd == "installRelease" {
		return a.requestRelease(true, id)
	}
	if cmd == "restartRelease" {
		if !a.updater.installed.Load() || !a.busy.CompareAndSwap(false, true) {
			return false
		}
		a.updater.restart = true
		a.view.Dispatch(a.view.Destroy)
		return true
	}
	if a.windowAction(cmd) {
		return true
	}
	if (cmd != "theme" && cmd != "scan" && cmd != "notesSeen" && cmd != "language" && cmd != "update") || !a.busy.CompareAndSwap(false, true) {
		return false
	}
	go a.perform(cmd, id, desired)
	return true
}

func alert(msg string) {
	windows.MessageBox(0, windows.StringToUTF16Ptr(msg), windows.StringToUTF16Ptr("runs"), windows.MB_ICONINFORMATION)
}

func main() {
	runtime.LockOSThread()
	windows.SetDefaultDllDirectories(windows.LOAD_LIBRARY_SEARCH_SYSTEM32)
	mutex, err := windows.CreateMutex(nil, false, windows.StringToUTF16Ptr(`Local\runs.StartupManager.1`))
	if err != nil {
		if err == windows.ERROR_ALREADY_EXISTS && restoreExisting() {
			return
		}
		alert("runs is already open or unavailable in this session.")
		return
	}
	var restart func()
	defer func() {
		windows.CloseHandle(mutex)
		if restart != nil {
			restart()
		}
	}()
	if version, err := webviewloader.GetInstalledVersion(); err != nil || version == "" {
		alert("runs requires Microsoft Edge WebView2 Runtime. Install the Evergreen Runtime from Microsoft and reopen runs.")
		return
	}
	home, err := windows.KnownFolderPath(windows.FOLDERID_LocalAppData, 0)
	if err != nil {
		alert("Could not open local app data.")
		return
	}
	dir := filepath.Join(home, "runs")
	if err = os.MkdirAll(dir, 0700); err != nil {
		alert("Could not create the runs data folder.")
		return
	}
	var secret [32]byte
	rand.Read(secret[:])
	a := &app{token: hex.EncodeToString(secret[:]), path: filepath.Join(dir, "settings.json")}
	a.updater.init()
	a.settings, err = loadSettings(a.path)
	if _, statErr := os.Stat(a.path); os.IsNotExist(statErr) {
		if previous, readErr := loadSettings(filepath.Join(home, "Vesper", "settings.json")); readErr == nil {
			a.settings = previous
		}
	}
	a.storageError = err != nil
	var area windows.Rect
	user32.NewProc("SystemParametersInfoW").Call(0x30, 0, uintptr(unsafe.Pointer(&area)), 0)
	dpi := uintptr(96)
	if proc := user32.NewProc("GetDpiForSystem"); proc.Find() == nil {
		if value, _, _ := proc.Call(); value > 0 {
			dpi = value
		}
	}
	scale := func(n int) int { return n * int(dpi) / 96 }
	w, h := int(area.Right-area.Left), int(area.Bottom-area.Top)
	if w <= 0 || h <= 0 {
		w, h = 1280, 800
	}
	width, height := min(scale(1280), w-40), min(scale(800), h-60)
	a.view = webview.NewWithOptions(webview.WebViewOptions{
		DataPath: filepath.Join(dir, "WebView"), AutoFocus: true,
		WindowOptions: webview.WindowOptions{Title: "runs", Width: uint(width), Height: uint(height), IconId: 1, Center: true},
	})
	if a.view == nil {
		alert("Could not start Microsoft Edge WebView2.")
		return
	}
	defer a.view.Destroy()
	dark := uint32(1)
	windows.NewLazySystemDLL("dwmapi.dll").NewProc("DwmSetWindowAttribute").Call(uintptr(a.view.Window()), 20, uintptr(unsafe.Pointer(&dark)), 4)
	a.view.SetSize(min(scale(540), width), min(scale(450), height), webview.HintMin)
	if !removeCaption(uintptr(a.view.Window())) {
		alert("Windows could not update the window frame.")
	}
	if a.view.Bind("runsRequest", a.request) != nil {
		alert("Could not initialize runs.")
		return
	}
	a.tray.onRestore = func() { a.view.Dispatch(func() { a.view.Eval("window.resumeUpdates?.()") }) }
	a.tray.init(uintptr(a.view.Window()))
	defer a.tray.remove()
	a.view.SetHtml(renderPage(a.token, a.settings))
	a.view.Run()
	if a.updater.restart {
		restart = a.updater.reopen
	}
}
