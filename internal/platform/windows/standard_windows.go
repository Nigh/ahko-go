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

// RequestElevation returns true only when a new process took over. Declining
// UAC leaves the current process available for standard-user launches.
func RequestElevation() (bool, error) {
	elevated, err := tokenElevated(windows.GetCurrentProcessToken())
	if err != nil || elevated {
		return false, err
	}
	exe, err := os.Executable()
	if err != nil {
		return false, err
	}
	err = shellOpen(exe, "runas")
	if errors.Is(err, windows.ERROR_CANCELLED) {
		return false, nil
	}
	return err == nil, err
}

// ShellExecuteEx cannot take a token. Run the same Shell operation in a
// short-lived copy of ahko using the current user's filtered UAC token.
func launchStandard(token windows.Token, path string) error {
	limited, err := token.GetLinkedToken()
	if err != nil {
		return fmt.Errorf("obtain standard user token: %w", err)
	}
	defer limited.Close()
	if err := requireStandard(limited); err != nil {
		return err
	}
	exe, err := os.Executable()
	if err != nil {
		return err
	}
	app, err := windows.UTF16PtrFromString(exe)
	if err != nil {
		return err
	}
	args, err := windows.UTF16PtrFromString(windows.ComposeCommandLine([]string{exe, "--open-standard", path}))
	if err != nil {
		return err
	}
	var si windows.StartupInfo
	si.Cb = uint32(unsafe.Sizeof(si))
	var pi windows.ProcessInformation
	create := windows.NewLazySystemDLL("advapi32.dll").NewProc("CreateProcessWithTokenW")
	ok, _, callErr := create.Call(uintptr(limited), 0, uintptr(unsafe.Pointer(app)), uintptr(unsafe.Pointer(args)),
		windows.CREATE_NO_WINDOW, 0, 0, uintptr(unsafe.Pointer(&si)), uintptr(unsafe.Pointer(&pi)))
	if ok == 0 {
		return fmt.Errorf("start standard user helper: %w", callErr)
	}
	windows.CloseHandle(pi.Thread)
	defer windows.CloseHandle(pi.Process)
	if _, err := windows.WaitForSingleObject(pi.Process, windows.INFINITE); err != nil {
		return err
	}
	var code uint32
	if err := windows.GetExitCodeProcess(pi.Process, &code); err != nil {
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
