//go:build windows && amd64

package main

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"syscall"
	"unsafe"
)

// Resolve system libraries from the actual Windows system directory.
// kernel32.dll is a Windows KnownDLL already loaded in the process.
var kernel32 = syscall.NewLazyDLL("kernel32.dll")

func systemDLL(name string) *syscall.LazyDLL {
	var path [32768]uint16
	n, _, _ := kernel32.NewProc("GetSystemDirectoryW").Call(uintptr(unsafe.Pointer(&path[0])), uintptr(len(path)))
	if n == 0 || n >= uintptr(len(path)) {
		panic("Windows system directory unavailable")
	}
	return syscall.NewLazyDLL(filepath.Join(syscall.UTF16ToString(path[:n]), name))
}

var (
	user32  = systemDLL("user32.dll")
	shell32 = systemDLL("shell32.dll")
)

func utf16(s string) *uint16 { return syscall.StringToUTF16Ptr(s) }

const (
	wmDestroy     = 0x0002
	wmClose       = 0x0010
	wmTimer       = 0x0113
	wmContextMenu = 0x007B
	wmLButtonUp   = 0x0202
	wmRButtonUp   = 0x0205
	wmNull        = 0
	wmApp         = 0x8000
	trayMessage   = wmApp + 1
	queryMessage  = wmApp + 2

	nimAdd            = 0
	nimModify         = 1
	nimDelete         = 2
	nimSetVersion     = 4
	nifMessage        = 1
	nifIcon           = 2
	nifTip            = 4
	nifGuid           = 0x20
	nifShowTip        = 0x80
	notifyVersion4    = 4
	ninSelect         = 0x400
	ninKeySelect      = 0x401
	stockRecycler     = 31
	stockRecyclerFull = 32
	shgsiIcon         = 0x100
	shgsiSmallIcon    = 1

	menuOpen    = 1001
	menuEmpty   = 1002
	menuRefresh = 1003
	menuQuit    = 1004
	timerID     = 1
)

const mutexName = "Local\\MiniBin.WinRust.4AA269C5-839A-49B7-8964-AD894B282A70"
const windowClass = "MiniBin.WinRust.Tray.4AA269C5"
const classTitle = "MiniBin WinRust companion"

type point struct{ x, y int32 }
type message struct {
	hwnd           uintptr
	message        uint32
	wparam, lparam uintptr
	time           uint32
	pt             point
	private        uint32
}
type windowClassEx struct {
	size, style                        uint32
	wndProc                            uintptr
	clsExtra, wndExtra                 int32
	instance, icon, cursor, background uintptr
	menuName, className                *uint16
	smallIcon                          uintptr
}
type guid struct {
	data1        uint32
	data2, data3 uint16
	data4        [8]byte
}

var trayGUID = guid{0x4aa269c5, 0x839a, 0x49b7, [8]byte{0x89, 0x64, 0xad, 0x89, 0x4b, 0x28, 0x2a, 0x70}}

type notifyIconData struct {
	size                uint32
	hwnd                uintptr
	id, flags, callback uint32
	icon                uintptr
	tip                 [128]uint16
	state, stateMask    uint32
	info                [256]uint16
	version             uint32
	infoTitle           [64]uint16
	infoFlags           uint32
	item                guid
	balloonIcon         uintptr
}
type stockIconInfo struct {
	size                     uint32
	icon                     uintptr
	sysImageIndex, iconIndex int32
	path                     [260]uint16
}
type queryBinInfo struct {
	size         uint32
	bytes, count int64
}

func queryRecycleBin() binStatus {
	info := queryBinInfo{size: uint32(unsafe.Sizeof(queryBinInfo{}))}
	r, _, _ := shell32.NewProc("SHQueryRecycleBinW").Call(0, uintptr(unsafe.Pointer(&info)))
	if int32(r) != 0 {
		return binStatus{}
	}
	return checkedStatus(info.count, info.bytes)
}

func permanentlyEmpty(hwnd uintptr) error {
	// The caller has just obtained an explicit default-No confirmation.
	// Keep Shell's normal progress and error behavior.
	r, _, _ := shell32.NewProc("SHEmptyRecycleBinW").Call(hwnd, 0, 1 /* SHERB_NOCONFIRMATION */)
	if int32(r) != 0 {
		return fmt.Errorf("Windows could not empty the Recycle Bin (0x%08X)", uint32(r))
	}
	return nil
}

func stockIcon(which uintptr) uintptr {
	info := stockIconInfo{size: uint32(unsafe.Sizeof(stockIconInfo{}))}
	r, _, _ := shell32.NewProc("SHGetStockIconInfo").Call(which, shgsiIcon|shgsiSmallIcon, uintptr(unsafe.Pointer(&info)))
	if int32(r) != 0 {
		return 0
	}
	return info.icon
}

func acquireMutex(name string) (uintptr, bool, error) {
	h, _, err := kernel32.NewProc("CreateMutexW").Call(0, 0, uintptr(unsafe.Pointer(utf16(name))))
	if h == 0 {
		return 0, false, err
	}
	if err == syscall.Errno(183) { // ERROR_ALREADY_EXISTS
		kernel32.NewProc("CloseHandle").Call(h)
		return 0, false, nil
	}
	return h, true, nil
}

type shellTray struct {
	hwnd, emptyIcon, fullIcon uintptr
}

func (s shellTray) data(status binStatus) notifyIconData {
	d := notifyIconData{
		size: uint32(unsafe.Sizeof(notifyIconData{})),
		hwnd: s.hwnd, id: 1, flags: nifMessage | nifIcon | nifTip | nifGuid | nifShowTip,
		callback: trayMessage, icon: s.emptyIcon, item: trayGUID,
	}
	if status.known && status.count > 0 {
		d.icon = s.fullIcon
	}
	tip := appName + " — " + status.summary()
	copy(d.tip[:], syscall.StringToUTF16(tip))
	return d
}
func (s shellTray) call(op uintptr, d *notifyIconData) bool {
	r, _, _ := shell32.NewProc("Shell_NotifyIconW").Call(op, uintptr(unsafe.Pointer(d)))
	return r != 0
}
func (s shellTray) add(b binStatus) bool    { d := s.data(b); return s.call(nimAdd, &d) }
func (s shellTray) modify(b binStatus) bool { d := s.data(b); return s.call(nimModify, &d) }
func (s shellTray) setVersion() bool {
	d := s.data(binStatus{})
	d.version = notifyVersion4
	return s.call(nimSetVersion, &d)
}
func (s shellTray) remove() { d := s.data(binStatus{}); s.call(nimDelete, &d) }

type app struct {
	hwnd       uintptr
	shell      shellTray
	tray       trayState
	restartMsg uint32
	busy       bool
	results    chan binStatus
	timerTicks int
	emptying   bool
}

var running *app // only the locked window thread accesses UI state

func (a *app) requestQuery() {
	if a.busy || a.emptying {
		return
	}
	a.busy = true
	hwnd := a.hwnd
	go func() {
		a.results <- queryRecycleBin()
		user32.NewProc("PostMessageW").Call(hwnd, queryMessage, 0, 0)
	}()
}
func (a *app) receiveQuery() {
	select {
	case s := <-a.results:
		a.busy = false
		a.tray.update(a.shell, s, false)
	default:
	}
}

func messageBox(hwnd uintptr, text, title string, flags uintptr) uintptr {
	r, _, _ := user32.NewProc("MessageBoxW").Call(hwnd, uintptr(unsafe.Pointer(utf16(text))), uintptr(unsafe.Pointer(utf16(title))), flags)
	return r
}
func (a *app) openBin() {
	r, _, _ := shell32.NewProc("ShellExecuteW").Call(a.hwnd, uintptr(unsafe.Pointer(utf16("open"))), uintptr(unsafe.Pointer(utf16("shell:RecycleBinFolder"))), 0, 0, 1)
	if r <= 32 {
		messageBox(a.hwnd, "Windows could not open the Recycle Bin.", appName, 0x10)
	}
}
func (a *app) emptyBin() {
	if a.emptying || a.busy {
		return
	}
	a.emptying = true
	defer func() { a.emptying = false; a.requestQuery() }()
	_, err := confirmEmpty(a.tray.status, func() bool {
		return messageBox(a.hwnd, "Permanently empty the Recycle Bin on all drives? This cannot be undone.", appName,
			0x4|0x30|0x100|0x10000 /* MB_YESNO | MB_ICONWARNING | MB_DEFBUTTON2 | MB_SETFOREGROUND */) == 6
	}, func() error { return permanentlyEmpty(a.hwnd) })
	if err != nil {
		messageBox(a.hwnd, err.Error(), appName, 0x10)
	}
}
func (a *app) popup() {
	menu, _, _ := user32.NewProc("CreatePopupMenu").Call()
	if menu == 0 {
		return
	}
	defer user32.NewProc("DestroyMenu").Call(menu)
	appendItem := func(flags, id uintptr, label string) {
		user32.NewProc("AppendMenuW").Call(menu, flags, id, uintptr(unsafe.Pointer(utf16(label))))
	}
	appendItem(0x1, 0, a.tray.status.summary()) // MF_GRAYED
	appendItem(0x800, 0, "")                    // MF_SEPARATOR
	appendItem(0, menuOpen, "Open Recycle Bin")
	flags := uintptr(0)
	if !a.tray.status.canEmpty() || a.emptying || a.busy {
		flags = 0x1
	}
	appendItem(flags, menuEmpty, "Empty Recycle Bin…")
	appendItem(0, menuRefresh, "Refresh")
	appendItem(0x800, 0, "")
	appendItem(0, menuQuit, "Exit")
	var pt point
	user32.NewProc("GetCursorPos").Call(uintptr(unsafe.Pointer(&pt)))
	user32.NewProc("SetForegroundWindow").Call(a.hwnd)
	cmd, _, _ := user32.NewProc("TrackPopupMenuEx").Call(menu, 0x100|0x2|0x80, uintptr(pt.x), uintptr(pt.y), a.hwnd, 0)
	user32.NewProc("PostMessageW").Call(a.hwnd, wmNull, 0, 0)
	switch cmd {
	case menuOpen:
		a.openBin()
	case menuEmpty:
		a.emptyBin()
	case menuRefresh:
		a.tray.shellRestart(a.shell)
		a.requestQuery()
	case menuQuit:
		user32.NewProc("DestroyWindow").Call(a.hwnd)
	}
}
func wndProc(hwnd uintptr, msg uint32, wp, lp uintptr) uintptr {
	a := running
	if a != nil {
		if msg == a.restartMsg {
			a.tray.shellRestart(a.shell)
			a.requestQuery()
			return 0
		}
		switch msg {
		case wmTimer:
			a.timerTicks++
			a.receiveQuery()
			// 5s timer; query/heartbeat on 15s intervals. Failed registration
			// retries on each tick. No redundant icon modification on query.
			if !a.tray.registered || a.timerTicks%3 == 0 {
				a.tray.update(a.shell, a.tray.status, true)
			}
			if a.timerTicks%3 == 0 {
				a.requestQuery()
			}
			return 0
		case queryMessage:
			a.receiveQuery()
			return 0
		case trayMessage:
			event := lp & 0xffff
			if a.tray.version4 {
				switch event {
				case wmContextMenu:
					a.popup()
				case ninSelect, ninKeySelect:
					a.openBin()
				}
			} else {
				switch event {
				case wmRButtonUp:
					a.popup()
				case wmLButtonUp:
					a.openBin()
				}
			}
			return 0
		case wmClose:
			user32.NewProc("DestroyWindow").Call(hwnd)
			return 0
		case wmDestroy:
			a.tray.close(a.shell)
			user32.NewProc("KillTimer").Call(hwnd, timerID)
			user32.NewProc("PostQuitMessage").Call(0)
			return 0
		}
	}
	r, _, _ := user32.NewProc("DefWindowProcW").Call(hwnd, uintptr(msg), wp, lp)
	return r
}

func runTray() error {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	h, owned, err := acquireMutex(mutexName)
	if err != nil {
		return err
	}
	if !owned {
		return nil
	}
	defer kernel32.NewProc("CloseHandle").Call(h)
	instance, _, _ := kernel32.NewProc("GetModuleHandleW").Call(0)
	className := utf16(windowClass)
	wc := windowClassEx{size: uint32(unsafe.Sizeof(windowClassEx{})), wndProc: syscall.NewCallback(wndProc), instance: instance, className: className}
	r, _, _ := user32.NewProc("RegisterClassExW").Call(uintptr(unsafe.Pointer(&wc)))
	if r == 0 {
		return errors.New("Could not register MiniBin window")
	}
	defer user32.NewProc("UnregisterClassW").Call(uintptr(unsafe.Pointer(className)), instance)
	// Hidden top-level window (not HWND_MESSAGE) receives broadcast TaskbarCreated.
	hwnd, _, _ := user32.NewProc("CreateWindowExW").Call(0, uintptr(unsafe.Pointer(className)), uintptr(unsafe.Pointer(utf16(classTitle))), 0,
		0, 0, 0, 0, 0, 0, instance, 0)
	if hwnd == 0 {
		return errors.New("Could not create MiniBin window")
	}
	defer user32.NewProc("DestroyWindow").Call(hwnd)
	empty, full := stockIcon(stockRecycler), stockIcon(stockRecyclerFull)
	if empty == 0 || full == 0 {
		if empty != 0 {
			user32.NewProc("DestroyIcon").Call(empty)
		}
		if full != 0 {
			user32.NewProc("DestroyIcon").Call(full)
		}
		return errors.New("Windows Recycle Bin icons unavailable")
	}
	defer user32.NewProc("DestroyIcon").Call(empty)
	defer user32.NewProc("DestroyIcon").Call(full)
	restart, _, _ := user32.NewProc("RegisterWindowMessageW").Call(uintptr(unsafe.Pointer(utf16("TaskbarCreated"))))
	if restart == 0 {
		return errors.New("Taskbar recovery message unavailable")
	}
	a := &app{hwnd: hwnd, shell: shellTray{hwnd, empty, full}, restartMsg: uint32(restart), results: make(chan binStatus, 1)}
	running = a
	defer func() { running = nil }()
	a.tray.update(a.shell, binStatus{}, true)
	defer a.tray.close(a.shell)
	a.requestQuery()
	timer, _, _ := user32.NewProc("SetTimer").Call(hwnd, timerID, 5000, 0)
	if timer == 0 {
		return errors.New("MiniBin timer unavailable")
	}
	defer user32.NewProc("KillTimer").Call(hwnd, timerID)
	var msg message
	for {
		r, _, _ := user32.NewProc("GetMessageW").Call(uintptr(unsafe.Pointer(&msg)), 0, 0, 0)
		if int32(r) == -1 {
			return errors.New("MiniBin message loop failed")
		}
		if r == 0 {
			return nil
		}
		user32.NewProc("TranslateMessage").Call(uintptr(unsafe.Pointer(&msg)))
		user32.NewProc("DispatchMessageW").Call(uintptr(unsafe.Pointer(&msg)))
	}
}
func main() {
	// Explicit safe entry point: version never registers a tray or reads bin.
	if len(os.Args) == 2 && os.Args[1] == "--version" {
		fmt.Println(appName + " " + version)
		return
	}
	if len(os.Args) != 1 {
		os.Exit(2)
	}
	if err := runTray(); err != nil {
		messageBox(0, err.Error(), appName, 0x10)
		os.Exit(1)
	}
}
