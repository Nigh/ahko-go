package app

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"

	"github.com/Nigh/ahko-go/internal/config"
	"github.com/Nigh/ahko-go/internal/platform/windows"
	"github.com/egoist/mygo"
)

func (a *application) applySettings(next config.Config, newAccel string) error {
	if a.saving.Peek() {
		return errors.New("settings save is already running")
	}
	spec, err := config.ParseHotkey(next.Hotkey)
	if err != nil {
		return err
	}
	oldCfg, oldPath := a.cfg, a.configPath
	oldAccel := a.hotkeyAccel
	registeredNew := !linuxDesktop && a.ready && newAccel != oldAccel
	if registeredNew {
		if err := mygo.GlobalShortcut.Register(newAccel, a.onHotkey); err != nil {
			return fmt.Errorf("global shortcut could not be registered: %w", err)
		}
	}
	manageStartup := !linuxDesktop && a.startupReady.Peek()
	if !manageStartup {
		next.AutoStart, next.AutoStartAdmin = oldCfg.AutoStart, oldCfg.AutoStartAdmin
	}
	a.saving.Set(true)
	go func() {
		info, folderErr := os.Stat(next.WatchFolder)
		if folderErr != nil {
			a.finishSettingsSave(registeredNew, newAccel, fmt.Errorf("Watch Folder is unavailable: %w", folderErr))
			return
		}
		if !info.IsDir() {
			a.finishSettingsSave(registeredNew, newAccel, errors.New("Choose an existing Watch Folder."))
			return
		}
		var oldEnabled, oldElevated, taskChanged bool
		if manageStartup {
			var taskErr error
			oldEnabled, oldElevated, taskErr = windows.StartupStatus(a.exePath)
			matches := true
			if taskErr == nil && next.AutoStart {
				matches, taskErr = windows.StartupMatches(a.exePath)
			}
			if taskErr != nil && (next.AutoStart || oldCfg.AutoStart) {
				a.finishSettingsSave(registeredNew, newAccel, fmt.Errorf("read startup task: %w", taskErr))
				return
			}
			taskChanged = taskErr == nil && (next.AutoStart != oldEnabled ||
				next.AutoStart && (next.AutoStartAdmin != oldElevated || !matches))
			if taskChanged {
				elevated := next.AutoStart && next.AutoStartAdmin
				if err := windows.SetStartup(a.exePath, next.AutoStart, elevated); err != nil {
					a.finishSettingsSave(registeredNew, newAccel, fmt.Errorf("update startup task: %w", err))
					return
				}
			}
		}
		path, saveErr := a.writeConfigAt(oldPath, next)
		if saveErr != nil {
			if taskChanged {
				if rollbackErr := windows.SetStartup(a.exePath, oldEnabled, oldElevated); rollbackErr != nil {
					saveErr = errors.Join(saveErr, fmt.Errorf("restore startup task: %w", rollbackErr))
				}
			}
			a.finishSettingsSave(registeredNew, newAccel, saveErr)
			return
		}
		a.mainWindow.Update(func() {
			if registeredNew && oldAccel != "" {
				mygo.GlobalShortcut.Unregister(oldAccel)
			}
			a.configMu.Lock()
			a.cfg, a.configPath = next, path
			a.configMu.Unlock()
			if registeredNew {
				a.hotkeyAccel, a.hotkeySpec = newAccel, spec
			}
			if manageStartup {
				a.startupOn, a.startupAdmin = next.AutoStart, next.AutoStartAdmin
			}
			a.configErr = nil
			a.saving.Set(false)
			a.status.Set("Settings saved.")
			a.closeSettingsPreview()
			a.reload(false)
		})
	}()
	return nil
}

func (a *application) finishSettingsSave(registeredNew bool, newAccel string, err error) {
	a.mainWindow.Update(func() {
		if registeredNew {
			mygo.GlobalShortcut.Unregister(newAccel)
		}
		a.saving.Set(false)
		a.status.Set(err.Error())
	})
}

func saveConfigAt(path string, next config.Config) (string, error) {
	base, err := os.UserConfigDir()
	if err != nil {
		return "", err
	}
	fallback := filepath.Join(base, "ahko-go", "setting.ini")
	if fallback != path {
		if _, err := os.Stat(fallback); err == nil {
			return "", errors.New("fallback config already exists; restart to load it before saving")
		} else if !errors.Is(err, fs.ErrNotExist) {
			return "", err
		}
	}
	if err := config.Save(path, next); err == nil {
		return path, nil
	} else if fallback == path {
		return "", err
	} else {
		firstErr := err
		if _, err := os.Stat(fallback); err == nil {
			return "", errors.Join(firstErr, errors.New("fallback config already exists; restart to load it before saving"))
		} else if !errors.Is(err, fs.ErrNotExist) {
			return "", errors.Join(firstErr, err)
		}
		if err := config.Save(fallback, next); err != nil {
			return "", errors.Join(firstErr, err)
		}
		return fallback, nil
	}
}
