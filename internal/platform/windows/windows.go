//go:build windows

package windows

import (
	"bytes"
	"encoding/binary"
	"encoding/xml"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"sync/atomic"
	"syscall"
	"unicode/utf16"
	"unsafe"

	"github.com/Nigh/ahko-go/internal/launcher"
	"github.com/Nigh/ahko-go/internal/scanner"
	"golang.org/x/sys/windows"
)

const (
	shellExecuteNoCloseProcess = 0x00000040
	shellExecuteNoAsync        = 0x00000100
	monitorDefaultToNearest    = 2
)

type InputEvent struct {
	Key        uint32
	KeyUp      bool
	Mouse      bool
	MouseX     int32
	MouseY     int32
	Modifiers  uint32
	RootWindow uintptr
}

var (
	user32   = syscall.NewLazyDLL("user32.dll")
	shell32  = syscall.NewLazyDLL("shell32.dll")
	kernel32 = syscall.NewLazyDLL("kernel32.dll")
)

func proc(dll *syscall.LazyDLL, name string) *syscall.LazyProc { return dll.NewProc(name) }

func Launch(path string, privilege scanner.Privilege) error {
	token := windows.GetCurrentProcessToken()
	elevated, err := tokenElevated(token)
	if err != nil {
		return err
	}
	if !privilegeChange(privilege, elevated) {
		return shellOpen(path, "open")
	}
	switch privilege {
	case scanner.Admin:
		return shellOpen(path, "runas")
	case scanner.Standard:
		return launchStandard(token, path)
	default:
		return errors.New("unknown launch privilege")
	}
}

func privilegeChange(requested scanner.Privilege, elevated bool) bool {
	if elevated {
		return requested != scanner.Admin
	}
	return requested != scanner.Standard
}

func shellOpen(path, verb string, args ...string) error {
	p, err := syscall.UTF16PtrFromString(path)
	if err != nil {
		return err
	}
	v, _ := syscall.UTF16PtrFromString(verb)
	var work *uint16
	if dir := workingDirectory(path); dir != "" {
		work, err = syscall.UTF16PtrFromString(dir)
		if err != nil {
			return err
		}
	}
	info := shellExecuteInfo{Size: uint32(unsafe.Sizeof(shellExecuteInfo{})), Mask: shellExecuteNoCloseProcess | shellExecuteNoAsync, Verb: v, File: p, Directory: work, Show: 1}
	if len(args) != 0 {
		info.Parameters, err = syscall.UTF16PtrFromString(windows.ComposeCommandLine(args))
		if err != nil {
			return err
		}
	}
	r, _, callErr := proc(shell32, "ShellExecuteExW").Call(uintptr(unsafe.Pointer(&info)))
	if r == 0 {
		if needsElevationRetry(verb, callErr) {
			return shellOpen(path, "runas")
		}
		if callErr != syscall.Errno(0) {
			if strings.EqualFold(filepath.Ext(path), ".ahk") && callErr == syscall.Errno(1155) {
				return fmt.Errorf("launch %q: no application is associated with .ahk files", path)
			}
			return fmt.Errorf("launch %q: %w", path, callErr)
		}
		return fmt.Errorf("launch %q failed; check file association", path)
	}
	if info.Process != 0 {
		syscall.CloseHandle(syscall.Handle(info.Process))
	}
	return nil
}

func needsElevationRetry(verb string, err error) bool {
	return verb == "open" && err == windows.ERROR_ELEVATION_REQUIRED
}

func workingDirectory(path string) string {
	if strings.EqualFold(filepath.Ext(path), ".lnk") {
		return ""
	}
	return filepath.Dir(path)
}

type shellExecuteInfo struct {
	Size                              uint32
	Mask                              uint32
	Owner                             uintptr
	Verb, File, Parameters, Directory *uint16
	Show                              int32
	Instance                          uintptr
	ID                                uintptr
	Class                             *uint16
	ClassKey                          uintptr
	HotKey                            uint32
	IconOrMonitor                     uintptr
	Process                           uintptr
}

type rect struct{ Left, Top, Right, Bottom int32 }
type monitorInfo struct {
	Size          uint32
	Monitor, Work rect
	Flags         uint32
}

func Foreground() (uintptr, int64) {
	hwnd, _, _ := proc(user32, "GetForegroundWindow").Call()
	if hwnd == 0 {
		return 0, 0
	}
	monitor, _, _ := proc(user32, "MonitorFromWindow").Call(hwnd, monitorDefaultToNearest)
	return hwnd, int64(monitor)
}

func IsWindowAt(hwnd uintptr, x, y int32) bool {
	point := uintptr(uint64(uint32(x)) | uint64(uint32(y))<<32)
	target, _, _ := proc(user32, "WindowFromPoint").Call(point)
	if target == 0 {
		return false
	}
	targetRoot, _, _ := proc(user32, "GetAncestor").Call(target, 2)
	windowRoot, _, _ := proc(user32, "GetAncestor").Call(hwnd, 2)
	if targetRoot == 0 {
		targetRoot = target
	}
	if windowRoot == 0 {
		windowRoot = hwnd
	}
	return target == hwnd || targetRoot == windowRoot
}

func IsFullscreen(hwnd uintptr) bool {
	if hwnd == 0 {
		return false
	}
	visible, _, _ := proc(user32, "IsWindowVisible").Call(hwnd)
	iconic, _, _ := proc(user32, "IsIconic").Call(hwnd)
	if visible == 0 || iconic != 0 || shellWindow(hwnd) {
		return false
	}
	maximized, _, _ := proc(user32, "IsZoomed").Call(hwnd)
	var window rect
	dwm := syscall.NewLazyDLL("dwmapi.dll").NewProc("DwmGetWindowAttribute")
	hr, _, _ := dwm.Call(hwnd, 9, uintptr(unsafe.Pointer(&window)), unsafe.Sizeof(window))
	if int32(hr) < 0 {
		ok, _, _ := proc(user32, "GetWindowRect").Call(hwnd, uintptr(unsafe.Pointer(&window)))
		if ok == 0 {
			return false
		}
	}
	monitor, _, _ := proc(user32, "MonitorFromWindow").Call(hwnd, 2)
	if monitor == 0 {
		return false
	}
	mi := monitorInfo{Size: uint32(unsafe.Sizeof(monitorInfo{}))}
	ok, _, _ := proc(user32, "GetMonitorInfoW").Call(monitor, uintptr(unsafe.Pointer(&mi)))
	bounds := launcher.Rect{X: int(window.Left), Y: int(window.Top), Width: int(window.Right - window.Left), Height: int(window.Bottom - window.Top)}
	monitorBounds := launcher.Rect{X: int(mi.Monitor.Left), Y: int(mi.Monitor.Top), Width: int(mi.Monitor.Right - mi.Monitor.Left), Height: int(mi.Monitor.Bottom - mi.Monitor.Top)}
	return ok != 0 && launcher.IsFullscreen(bounds, monitorBounds, true, false, maximized != 0, false)
}

func shellWindow(hwnd uintptr) bool {
	buf := make([]uint16, 256)
	n, _, _ := proc(user32, "GetClassNameW").Call(hwnd, uintptr(unsafe.Pointer(&buf[0])), uintptr(len(buf)))
	if n == 0 {
		return false
	}
	name := syscall.UTF16ToString(buf[:n])
	return name == "Progman" || name == "WorkerW" || name == "Shell_TrayWnd" || name == "Shell_SecondaryTrayWnd" || name == "Shell_Desktop" || name == "#32769"
}

const (
	whKeyboardLL  = 13
	whMouseLL     = 14
	wmQuit        = 0x0012
	wmKeyDown     = 0x0100
	wmKeyUp       = 0x0101
	wmSysKeyDown  = 0x0104
	wmSysKeyUp    = 0x0105
	wmLButtonDown = 0x0201
	wmRButtonDown = 0x0204
	wmMButtonDown = 0x0207
	wmXButtonDown = 0x020B
)

type point struct{ X, Y int32 }
type lowLevelKeyboard struct {
	VK, Scan, Flags, Time uint32
	Extra                 uintptr
}
type lowLevelMouse struct {
	Point                  point
	MouseData, Flags, Time uint32
	Extra                  uintptr
}
type message struct {
	Window         uintptr
	ID             uint32
	WParam, LParam uintptr
	Time           uint32
	Point          point
	Private        uint32
}
type hookEventQueue struct{ events chan InputEvent }

var (
	activeHookEvents  atomic.Pointer[hookEventQueue]
	inputHookCallback = syscall.NewCallback(inputHookProc)
)

func inputHookProc(code, wp uintptr, lp unsafe.Pointer) uintptr {
	if int32(code) >= 0 {
		if queue := activeHookEvents.Load(); queue != nil {
			var event InputEvent
			switch uint32(wp) {
			case wmKeyDown, wmSysKeyDown, wmKeyUp, wmSysKeyUp:
				event.RootWindow = rootForeground()
				event.Key = (*lowLevelKeyboard)(lp).VK
				event.KeyUp = uint32(wp) == wmKeyUp || uint32(wp) == wmSysKeyUp
				event.Modifiers = modifierState()
				sendHookEvent(queue, event)
				if shouldSuppressKeyboardMessage(uint32(wp)) {
					return uintptr(1)
				}
			case wmLButtonDown, wmRButtonDown, wmMButtonDown, wmXButtonDown:
				event.RootWindow = rootForeground()
				event.Mouse = true
				mouse := (*lowLevelMouse)(lp)
				event.MouseX, event.MouseY = mouse.Point.X, mouse.Point.Y
				sendHookEvent(queue, event)
			}
		}
	}
	result, _, _ := proc(user32, "CallNextHookEx").Call(0, code, wp, uintptr(lp))
	return result
}

// Passing releases lets Windows clear keys pressed before the hook started.
func shouldSuppressKeyboardMessage(message uint32) bool {
	return message == wmKeyDown || message == wmSysKeyDown
}

func sendHookEvent(queue *hookEventQueue, event InputEvent) {
	select {
	case queue.events <- event:
	default:
	}
}

func StartInputHooks(handler func(InputEvent)) (func(), error) {
	if handler == nil {
		return nil, errors.New("input hook handler is nil")
	}
	events := make(chan InputEvent, 256)
	queue := &hookEventQueue{events: events}
	if !activeHookEvents.CompareAndSwap(nil, queue) {
		return nil, errors.New("input hooks are already active")
	}
	stopDispatch := make(chan struct{})
	dispatchDone := make(chan struct{})
	go func() {
		defer close(dispatchDone)
		for {
			select {
			case <-stopDispatch:
				return
			case event := <-events:
				handler(event)
			}
		}
	}()
	ready := make(chan error, 1)
	threadDone := make(chan struct{})
	var threadID uintptr
	go func() {
		defer close(threadDone)
		runtime.LockOSThread()
		defer runtime.UnlockOSThread()
		id, _, _ := proc(kernel32, "GetCurrentThreadId").Call()
		threadID = id
		var msg message
		proc(user32, "PeekMessageW").Call(uintptr(unsafe.Pointer(&msg)), 0, 0, 0, 0)
		keyboard, _, errK := proc(user32, "SetWindowsHookExW").Call(whKeyboardLL, inputHookCallback, 0, 0)
		mouse, _, errM := proc(user32, "SetWindowsHookExW").Call(whMouseLL, inputHookCallback, 0, 0)
		if keyboard == 0 || mouse == 0 {
			if keyboard != 0 {
				proc(user32, "UnhookWindowsHookEx").Call(keyboard)
			}
			if mouse != 0 {
				proc(user32, "UnhookWindowsHookEx").Call(mouse)
			}
			activeHookEvents.CompareAndSwap(queue, nil)
			close(stopDispatch)
			if keyboard == 0 {
				ready <- fmt.Errorf("install keyboard hook: %w", nonzeroError(errK))
			} else {
				ready <- fmt.Errorf("install mouse hook: %w", nonzeroError(errM))
			}
			return
		}
		ready <- nil
		for {
			r, _, _ := proc(user32, "GetMessageW").Call(uintptr(unsafe.Pointer(&msg)), 0, 0, 0)
			if int32(r) <= 0 || msg.ID == wmQuit {
				break
			}
		}
		proc(user32, "UnhookWindowsHookEx").Call(keyboard)
		proc(user32, "UnhookWindowsHookEx").Call(mouse)
		activeHookEvents.CompareAndSwap(queue, nil)
		close(stopDispatch)
	}()
	if err := <-ready; err != nil {
		<-threadDone
		<-dispatchDone
		return nil, err
	}
	var once sync.Once
	return func() {
		once.Do(func() {
			activeHookEvents.CompareAndSwap(queue, nil)
			proc(user32, "PostThreadMessageW").Call(threadID, wmQuit, 0, 0)
			<-threadDone
			<-dispatchDone
		})
	}, nil
}

func rootForeground() uintptr {
	hwnd := foregroundHandle()
	if hwnd == 0 {
		return 0
	}
	root, _, _ := proc(user32, "GetAncestor").Call(hwnd, 2)
	if root != 0 {
		return root
	}
	return hwnd
}
func modifierState() uint32 {
	var state uint32
	for _, key := range []struct {
		vk   uintptr
		mask uint32
	}{{0x11, 1}, {0x12, 2}, {0x10, 4}, {0x5b, 8}, {0x5c, 8}} {
		value, _, _ := proc(user32, "GetAsyncKeyState").Call(key.vk)
		if uint16(value)&0x8000 != 0 {
			state |= key.mask
		}
	}
	return state
}
func foregroundHandle() uintptr { h, _, _ := proc(user32, "GetForegroundWindow").Call(); return h }
func nonzeroError(err error) error {
	if err == syscall.Errno(0) {
		return errors.New("Windows API returned failure without an error")
	}
	return err
}

func StartupStatus(_ string) (enabled, elevated bool, err error) {
	task, exists, err := readStartupTask()
	if err != nil || !exists || !ownsStartupTask(task) {
		return false, false, err
	}
	return task.Enabled, strings.EqualFold(task.RunLevel, "HighestAvailable"), nil
}

func StartupMatches(exe string) (bool, error) {
	task, exists, err := readStartupTask()
	if err != nil || !exists || !ownsStartupTask(task) {
		return false, err
	}
	return task.TriggerEnabled && task.TriggerUser == task.User && task.LogonType == "InteractiveToken" &&
		!task.BlockBattery && !task.StopOnBattery && task.TimeLimit == "PT0S" &&
		strings.EqualFold(filepath.Clean(strings.Trim(task.Command, `"`)), filepath.Clean(exe)), nil
}

func SetStartup(exe string, enabled, elevated bool) error {
	task, exists, err := readStartupTask()
	if err != nil {
		return err
	}
	if exists && !ownsStartupTask(task) {
		return errors.New("startup task \\ahko-go belongs to another program")
	}
	if !enabled && !exists {
		return nil
	}
	token := windows.GetCurrentProcessToken()
	user, err := token.GetTokenUser()
	if err != nil {
		return err
	}
	sid := user.User.Sid.String()
	if exists && task.User != sid {
		return errors.New("startup task belongs to another Windows account")
	}
	if enabled && !ownsStartupAction(exe, StartupTaskMarker) {
		return errors.New("startup requires the installed ahko.exe")
	}
	if startupTaskNeedsElevation(elevated, exists, task.RunLevel) {
		admin, err := tokenElevated(token)
		if err != nil {
			return err
		}
		if !admin {
			mode := "off"
			if enabled {
				mode = "standard"
				if elevated {
					mode = "admin"
				}
			}
			return elevateStartup(exe, mode, sid)
		}
	}
	path := ""
	if enabled {
		data, err := xml.Marshal(startupTask(exe, sid, elevated))
		if err != nil {
			return err
		}
		file, err := os.CreateTemp("", "ahko-task-*.xml")
		if err != nil {
			return err
		}
		path = file.Name()
		defer os.Remove(path)
		units := utf16.Encode([]rune("\ufeff" + string(data)))
		payload, err := binary.Append(nil, binary.LittleEndian, units)
		if err != nil {
			file.Close()
			return err
		}
		_, writeErr := file.Write(payload)
		if err := errors.Join(writeErr, file.Close()); err != nil {
			return err
		}
		// Don't allow another process to substitute its own action between
		// writing the XML and schtasks importing it with our privileges.
		name, err := windows.UTF16PtrFromString(path)
		if err != nil {
			return err
		}
		lock, err := windows.CreateFile(name, 0, windows.FILE_SHARE_READ, nil, windows.OPEN_EXISTING, windows.FILE_ATTRIBUTE_NORMAL, 0)
		if err != nil {
			return err
		}
		defer windows.CloseHandle(lock)
		actual, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		if !bytes.Equal(actual, payload) {
			return errors.New("startup task XML changed before registration")
		}
	}
	cmd, err := taskCommand(startupTaskArgs(path, exists)...)
	if err != nil {
		return err
	}
	if out, err := cmd.CombinedOutput(); err != nil {
		return fmt.Errorf("schtasks: %w: %s", err, strings.TrimSpace(string(out)))
	}
	return nil
}

// ConfigureStartup accepts only a fixed operation for this executable and
// account. Never elevate an arbitrary command or a caller-supplied XML file.
func ConfigureStartup(mode, sid string) error {
	token := windows.GetCurrentProcessToken()
	admin, err := tokenElevated(token)
	if err != nil || !admin {
		return windows.ERROR_ACCESS_DENIED
	}
	user, err := token.GetTokenUser()
	if err != nil || user.User.Sid.String() != sid {
		return windows.ERROR_ACCESS_DENIED
	}
	if mode != "admin" && mode != "standard" && mode != "off" {
		return windows.ERROR_INVALID_PARAMETER
	}
	exe, err := os.Executable()
	if err != nil {
		return err
	}
	return SetStartup(exe, mode != "off", mode == "admin")
}

func taskCommand(args ...string) (*exec.Cmd, error) {
	dir, err := windows.GetSystemDirectory()
	if err != nil {
		return nil, err
	}
	cmd := exec.Command(filepath.Join(dir, "schtasks.exe"), args...)
	cmd.SysProcAttr = &syscall.SysProcAttr{HideWindow: true, CreationFlags: windows.CREATE_NO_WINDOW}
	return cmd, nil
}

func readStartupTask() (taskXML, bool, error) {
	cmd, err := taskCommand("/Query", "/TN", `\ahko-go`, "/XML")
	if err != nil {
		return taskXML{}, false, err
	}
	out, err := cmd.Output()
	if err != nil {
		var exit *exec.ExitError
		if errors.As(err, &exit) && exit.ExitCode() == 1 {
			exists, statErr := startupTaskFileExists(os.Getenv("SystemRoot"))
			if statErr != nil {
				return taskXML{}, false, fmt.Errorf("confirm startup task absence: %w", statErr)
			}
			if !exists {
				return taskXML{}, false, nil
			}
		}
		return taskXML{}, false, taskError(err, "query")
	}
	xmlData, err := decodeTaskXML(out)
	if err != nil {
		return taskXML{}, false, fmt.Errorf("read ahko-go startup task: %w", err)
	}
	task := taskXML{Enabled: true, TriggerEnabled: true}
	if err := xml.Unmarshal(xmlData, &task); err != nil {
		return taskXML{}, false, fmt.Errorf("read ahko-go startup task: %w", err)
	}
	return task, true, nil
}

func startupTaskFileExists(systemRoot string) (bool, error) {
	if systemRoot == "" {
		return false, errors.New("SystemRoot is empty")
	}
	_, err := os.Stat(filepath.Join(systemRoot, "System32", "Tasks", "ahko-go"))
	if errors.Is(err, os.ErrNotExist) {
		return false, nil
	}
	return err == nil, err
}

func ownsStartupTask(task taskXML) bool {
	return ownsStartupAction(task.Command, task.Arguments)
}

func elevateStartup(executable, mode, sid string) error {
	file, err := syscall.UTF16PtrFromString(executable)
	if err != nil {
		return err
	}
	verb, _ := syscall.UTF16PtrFromString("runas")
	parameters, err := syscall.UTF16PtrFromString("--configure-startup " + mode + " " + sid)
	if err != nil {
		return err
	}
	info := shellExecuteInfo{
		Size: uint32(unsafe.Sizeof(shellExecuteInfo{})), Mask: shellExecuteNoCloseProcess | shellExecuteNoAsync,
		Verb: verb, File: file, Parameters: parameters, Show: 0,
	}
	ok, _, callErr := proc(shell32, "ShellExecuteExW").Call(uintptr(unsafe.Pointer(&info)))
	if ok == 0 {
		return fmt.Errorf("UAC elevation for startup task failed: %w", nonzeroError(callErr))
	}
	if info.Process == 0 {
		return errors.New("UAC startup task process handle is missing")
	}
	defer syscall.CloseHandle(syscall.Handle(info.Process))
	if _, err := syscall.WaitForSingleObject(syscall.Handle(info.Process), syscall.INFINITE); err != nil {
		return err
	}
	var code uint32
	if err := syscall.GetExitCodeProcess(syscall.Handle(info.Process), &code); err != nil {
		return err
	}
	if code != 0 {
		return errors.New("could not update startup task; authorize with the same Windows account")
	}
	return nil
}

func taskError(err error, action string) error {
	return fmt.Errorf("schtasks %s ahko-go task: %w", action, err)
}
