//go:build windows

package update

import (
	"crypto/rand"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"syscall"
	"time"
	"unsafe"

	"golang.org/x/sys/windows"
)

const (
	moveReplaceExisting = 1
	moveWriteThrough    = 8
	createNoWindow      = 0x08000000
)

var confirmToken string

func ScheduleReplacement(current, staged string) error {
	if err := validateReplacementPaths(current, staged); err != nil {
		return err
	}
	ready, err := os.CreateTemp("", "ahko-update-ready-*.tmp")
	if err != nil {
		return fmt.Errorf("create update readiness marker: %w", err)
	}
	readyPath := ready.Name()
	if err := ready.Close(); err != nil {
		_ = os.Remove(readyPath)
		return err
	}
	if err := os.Remove(readyPath); err != nil {
		return err
	}
	cmd := exec.Command(current, "--apply-update", current, staged, readyPath)
	cmd.SysProcAttr = &syscall.SysProcAttr{HideWindow: true, CreationFlags: createNoWindow}
	cmd.Stdout, cmd.Stderr = io.Discard, io.Discard
	if err := cmd.Start(); err != nil {
		return fmt.Errorf("start update helper: %w", err)
	}
	done := make(chan error, 1)
	go func() { done <- cmd.Wait() }()
	defer os.Remove(readyPath)
	timer := time.NewTimer(15 * time.Second)
	defer timer.Stop()
	// ponytail: bounded marker polling avoids a second IPC channel; use a named pipe only if measured handoff latency matters.
	ticker := time.NewTicker(25 * time.Millisecond)
	defer ticker.Stop()
	for {
		if status, err := os.ReadFile(readyPath); err == nil {
			switch string(status) {
			case "ready":
				return nil
			default:
				if strings.HasPrefix(string(status), "error: ") {
					return errors.New(strings.TrimPrefix(string(status), "error: "))
				}
				_ = cmd.Process.Kill()
				<-done
				return errors.New("update helper returned invalid readiness status")
			}
		} else if !errors.Is(err, os.ErrNotExist) {
			_ = cmd.Process.Kill()
			<-done
			return fmt.Errorf("read update readiness marker: %w", err)
		}
		select {
		case err := <-done:
			if err != nil {
				return fmt.Errorf("update helper exited before readiness: %w", err)
			}
			return errors.New("update helper exited before readiness")
		case <-timer.C:
			_ = cmd.Process.Kill()
			<-done
			return errors.New("update helper did not become ready")
		case <-ticker.C:
		}
	}
}

func signalHelperStatus(path, status string) error {
	file, err := os.CreateTemp(filepath.Dir(path), ".ahko-update-status-*")
	if err != nil {
		return err
	}
	name := file.Name()
	defer os.Remove(name)
	if _, err := io.WriteString(file, status); err != nil {
		_ = file.Close()
		return err
	}
	if err := file.Sync(); err != nil {
		_ = file.Close()
		return err
	}
	if err := file.Close(); err != nil {
		return err
	}
	return os.Link(name, path)
}

func ApplyReplacement(current, staged, readyPath string) (retErr error) {
	if err := validateReplacementPaths(current, staged); err != nil {
		return err
	}
	if err := validateReadinessPath(readyPath); err != nil {
		return err
	}
	readySent := false
	defer func() {
		if retErr != nil && !readySent {
			_ = signalHelperStatus(readyPath, "error: "+retErr.Error())
		}
	}()
	self, err := os.Executable()
	if err != nil || !samePath(self, current) {
		return errors.New("update helper target does not match its executable")
	}
	parent, err := windows.OpenProcess(windows.PROCESS_QUERY_LIMITED_INFORMATION|windows.SYNCHRONIZE, false, uint32(os.Getppid()))
	if err != nil {
		return fmt.Errorf("open parent process: %w", err)
	}
	defer windows.CloseHandle(parent)
	var parentPath [32768]uint16
	size := uint32(len(parentPath))
	if err := windows.QueryFullProcessImageName(parent, 0, &parentPath[0], &size); err != nil {
		return fmt.Errorf("verify parent process: %w", err)
	}
	if !samePath(windows.UTF16ToString(parentPath[:size]), current) {
		return errors.New("update helper was not started by the target application")
	}
	token, err := randomToken()
	if err != nil {
		return err
	}
	if err := signalHelperStatus(readyPath, "ready"); err != nil {
		return err
	}
	readySent = true
	result, err := windows.WaitForSingleObject(parent, windows.INFINITE)
	if err != nil {
		return reportReplacementError(fmt.Errorf("wait for application exit: %w", err))
	}
	if result != windows.WAIT_OBJECT_0 {
		return reportReplacementError(fmt.Errorf("wait for application exit returned %d", result))
	}
	backup := current + ".ahko-rollback-" + token
	if err := copyFile(current, backup); err != nil {
		return reportReplacementError(errors.Join(fmt.Errorf("back up current executable: %w", err), restartPrevious(current)))
	}
	if err := moveFile(staged, current); err != nil {
		_ = os.Remove(backup)
		return reportReplacementError(errors.Join(fmt.Errorf("replace executable: %w", err), restartPrevious(current)))
	}
	cmd := exec.Command(current, "--confirm-update", token)
	cmd.SysProcAttr = &syscall.SysProcAttr{HideWindow: true, CreationFlags: createNoWindow}
	cmd.Stdout, cmd.Stderr = io.Discard, io.Discard
	if err := cmd.Start(); err != nil {
		rollbackErr := moveFile(backup, current)
		var restartErr error
		if rollbackErr == nil {
			restartErr = restartPrevious(current)
		}
		return reportReplacementError(errors.Join(fmt.Errorf("start updated application: %w", err), rollbackErr, restartErr))
	}
	done := make(chan error, 1)
	go func() { done <- cmd.Wait() }()
	timer := time.NewTimer(30 * time.Second)
	defer timer.Stop()
	// ponytail: bounded marker polling avoids a second IPC channel; use a named pipe only if measured confirmation latency matters.
	ticker := time.NewTicker(100 * time.Millisecond)
	defer ticker.Stop()
	for {
		select {
		case <-ticker.C:
			if _, err := os.Stat(backup); errors.Is(err, os.ErrNotExist) {
				return nil
			}
		case err := <-done:
			if _, statErr := os.Stat(backup); errors.Is(statErr, os.ErrNotExist) {
				return nil
			}
			rollbackErr := moveFile(backup, current)
			var restartErr error
			if rollbackErr == nil {
				restartErr = restartPrevious(current)
			}
			return reportReplacementError(errors.Join(fmt.Errorf("updated application exited before confirmation: %v", err), rollbackErr, restartErr))
		case <-timer.C:
			if _, err := os.Stat(backup); errors.Is(err, os.ErrNotExist) {
				return nil
			}
			if err := cmd.Process.Kill(); err != nil && !errors.Is(err, os.ErrProcessDone) {
				return reportReplacementError(fmt.Errorf("stop unconfirmed update: %w", err))
			}
			<-done
			if _, err := os.Stat(backup); errors.Is(err, os.ErrNotExist) {
				if err := restartPrevious(current); err != nil {
					return reportReplacementError(fmt.Errorf("restart confirmed update: %w", err))
				}
				return nil
			}
			if err := moveFile(backup, current); err != nil {
				return reportReplacementError(fmt.Errorf("update timed out and rollback failed: %w", err))
			}
			if err := restartPrevious(current); err != nil {
				return reportReplacementError(fmt.Errorf("previous executable restored but could not restart: %w", err))
			}
			return reportReplacementError(errors.New("updated application did not start; previous executable restored and restarted"))
		}
	}
}

func restartPrevious(path string) error {
	cmd := exec.Command(path, "--restart-after-update")
	cmd.SysProcAttr = &syscall.SysProcAttr{HideWindow: true, CreationFlags: createNoWindow}
	cmd.Stdout, cmd.Stderr = io.Discard, io.Discard
	if err := cmd.Start(); err != nil {
		return fmt.Errorf("restart previous application: %w", err)
	}
	return cmd.Process.Release()
}

func ShowUpdateError(message string) {
	text, err := syscall.UTF16PtrFromString(message)
	if err != nil {
		text, _ = syscall.UTF16PtrFromString("ahko update failed")
	}
	title, _ := syscall.UTF16PtrFromString("ahko")
	proc := syscall.NewLazyDLL("user32.dll").NewProc("MessageBoxW")
	proc.Call(0, uintptr(unsafe.Pointer(text)), uintptr(unsafe.Pointer(title)), 0x10)
}

func reportReplacementError(err error) error {
	ShowUpdateError(err.Error())
	return err
}

func SetConfirmationToken(token string) error {
	if len(token) != 32 {
		return errors.New("invalid update confirmation token")
	}
	for _, c := range token {
		if !(c >= '0' && c <= '9' || c >= 'a' && c <= 'f') {
			return errors.New("invalid update confirmation token")
		}
	}
	confirmToken = token
	return nil
}

func ConfirmationToken() string { return confirmToken }

func ConfirmReplacement(token string) error {
	if err := SetConfirmationToken(token); err != nil {
		return err
	}
	exe, err := os.Executable()
	if err != nil {
		return err
	}
	backup := exe + ".ahko-rollback-" + token
	if err := os.Remove(backup); err != nil && !errors.Is(err, os.ErrNotExist) {
		return err
	}
	confirmToken = ""
	return nil
}

func validateReplacementPaths(current, staged string) error {
	if current == "" || staged == "" || !samePath(staged, current+".new") {
		return errors.New("update paths must be the current executable and its .new sibling")
	}
	return nil
}
func validateReadinessPath(path string) error {
	abs, err := filepath.Abs(path)
	if err != nil {
		return err
	}
	temp, err := filepath.Abs(os.TempDir())
	if err != nil {
		return err
	}
	name := strings.ToLower(filepath.Base(abs))
	if !samePath(filepath.Dir(abs), temp) || !strings.HasPrefix(name, "ahko-update-ready-") || !strings.HasSuffix(name, ".tmp") {
		return errors.New("update readiness marker must be in the system temp folder")
	}
	return nil
}

func samePath(a, b string) bool {
	aa, errA := filepath.Abs(filepath.Clean(a))
	bb, errB := filepath.Abs(filepath.Clean(b))
	return errA == nil && errB == nil && strings.EqualFold(aa, bb)
}

func randomToken() (string, error) {
	var b [16]byte
	if _, err := rand.Read(b[:]); err != nil {
		return "", err
	}
	return fmt.Sprintf("%x", b), nil
}

func copyFile(src, dst string) error {
	in, err := os.Open(src)
	if err != nil {
		return err
	}
	defer in.Close()
	info, err := in.Stat()
	if err != nil {
		return err
	}
	out, err := os.OpenFile(dst, os.O_CREATE|os.O_EXCL|os.O_WRONLY, info.Mode().Perm())
	if err != nil {
		return err
	}
	if _, err = io.Copy(out, in); err == nil {
		err = out.Sync()
	}
	closeErr := out.Close()
	if err != nil {
		_ = os.Remove(dst)
		return err
	}
	if closeErr != nil {
		_ = os.Remove(dst)
		return closeErr
	}
	return nil
}

func moveFile(src, dst string) error {
	source, err := syscall.UTF16PtrFromString(src)
	if err != nil {
		return err
	}
	destination, err := syscall.UTF16PtrFromString(dst)
	if err != nil {
		return err
	}
	result, _, callErr := syscall.NewLazyDLL("kernel32.dll").NewProc("MoveFileExW").Call(
		uintptr(unsafe.Pointer(source)), uintptr(unsafe.Pointer(destination)), moveReplaceExisting|moveWriteThrough,
	)
	if result == 0 {
		return callErr
	}
	return nil
}
