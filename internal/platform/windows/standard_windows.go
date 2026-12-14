package windows

import (
	"errors"
	"fmt"
	"os"
	"syscall"
	"unsafe"

	"golang.org/x/sys/windows"
)

// Token.IsElevated also returns false on query failure, which is unsafe here.
func tokenElevated(token windows.Token) (bool, error) {
	var elevated, size uint32
	err := windows.GetTokenInformation(token, windows.TokenElevation, (*byte)(unsafe.Pointer(&elevated)), uint32(unsafe.Sizeof(elevated)), &size)
	if err != nil {
		return false, fmt.Errorf("query launch privileges: %w", err)
	}
	return elevated != 0, nil
}

// RequireAdministrator reports whether an elevated process took over.
func RequireAdministrator() (bool, error) {
	elevated, err := tokenElevated(windows.GetCurrentProcessToken())
	if err != nil || elevated {
		return false, err
	}
	exe, err := os.Executable()
	if err != nil {
		return false, err
	}
	return elevateLauncher(exe, os.Args[1:], shellOpen)
}

func elevateLauncher(exe string, args []string, open func(string, string, ...string) error) (bool, error) {
	// Never loop if Windows starts the replacement without elevation.
	// Update confirmation must also retain the process the updater monitors.
	if len(args) != 0 && (args[0] == "--elevated" || args[0] == "--confirm-update") {
		return false, errors.New("ahko requires administrator privileges.")
	}
	err := open(exe, "runas", "--elevated")
	if errors.Is(err, windows.ERROR_CANCELLED) {
		return false, errors.New("Administrator permission was denied. ahko cannot start without it.")
	}
	return err == nil, err
}

// Inherit the desktop shell's standard token instead of assigning its
// in-use token to a new process. The helper checks its own token again.
func launchStandard(token windows.Token, path string) error {
	var pid uint32
	if _, err := windows.GetWindowThreadProcessId(windows.GetShellWindow(), &pid); err != nil {
		return fmt.Errorf("locate desktop shell: %w", err)
	}
	parent, err := windows.OpenProcess(windows.PROCESS_QUERY_LIMITED_INFORMATION|windows.PROCESS_CREATE_PROCESS, false, pid)
	if err != nil {
		return fmt.Errorf("open desktop shell: %w", err)
	}
	defer windows.CloseHandle(parent)
	var limited windows.Token
	if err := windows.OpenProcessToken(parent, windows.TOKEN_QUERY, &limited); err != nil {
		return fmt.Errorf("query desktop shell token: %w", err)
	}
	defer limited.Close()
	if err := requireStandard(limited); err != nil {
		return err
	}
	current, err := token.GetTokenUser()
	if err != nil {
		return err
	}
	desktop, err := limited.GetTokenUser()
	if err != nil {
		return err
	}
	if !current.User.Sid.Equals(desktop.User.Sid) {
		return fmt.Errorf("desktop belongs to another user: %w", windows.ERROR_ACCESS_DENIED)
	}
	exe, err := os.Executable()
	if err != nil {
		return err
	}
	_, handle, err := syscall.StartProcess(exe, []string{exe, "--open-standard", path}, &syscall.ProcAttr{
		Env:   os.Environ(),
		Files: []uintptr{0, 0, 0},
		Sys: &syscall.SysProcAttr{
			ParentProcess:    syscall.Handle(parent),
			NoInheritHandles: true,
			CreationFlags:    windows.CREATE_NO_WINDOW,
		},
	})
	if err != nil {
		return fmt.Errorf("start standard user helper: %w", err)
	}
	process := windows.Handle(handle)
	defer windows.CloseHandle(process)
	if _, err := windows.WaitForSingleObject(process, windows.INFINITE); err != nil {
		return err
	}
	var code uint32
	if err := windows.GetExitCodeProcess(process, &code); err != nil {
		return err
	}
	if code != 0 {
		return fmt.Errorf("open %q as standard user: %w", path, syscall.Errno(code))
	}
	return nil
}

func requireStandard(token windows.Token) error {
	elevated, err := tokenElevated(token)
	if err != nil {
		return err
	}
	if elevated {
		return windows.ERROR_ACCESS_DENIED
	}
	return nil
}

// OpenStandard is the helper entry point. Never call Launch recursively or
// trust the caller to have supplied a filtered token.
func OpenStandard(path string) int {
	err := requireStandard(windows.GetCurrentProcessToken())
	if err == nil {
		err = shellOpen(path, "open")
	}
	if err == nil {
		return 0
	}
	var code syscall.Errno
	if errors.As(err, &code) && code != 0 {
		return int(code)
	}
	return int(windows.ERROR_GEN_FAILURE)
}
