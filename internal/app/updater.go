package app

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"time"

	"github.com/Nigh/ahko-go/internal/config"
	"github.com/Nigh/ahko-go/internal/meta"
	"github.com/Nigh/ahko-go/internal/update"
	"github.com/egoist/mygo"
	"github.com/egoist/mygo/netproxy"
)

func (a *application) checkUpdates(manual bool) {
	if meta.UpdateManifestURL == "" {
		if manual {
			a.status.Set("Go update channel is not configured. Old AHK releases are blocked.")
		}
		return
	}
	cfg, configPath := a.cfg, a.configPath
	if !manual && !dueForUpdateCheck(cfg) {
		return
	}
	if a.updateBusy {
		return
	}
	a.updateBusy = true
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	go func() {
		defer cancel()
		defer func() { a.mainWindow.Update(func() { a.updateBusy = false }) }()
		client := &http.Client{Transport: netproxy.Transport(), Timeout: 30 * time.Second}
		result, err := update.Check(ctx, client, meta.UpdateManifestURL, meta.Version, runtime.GOOS, runtime.GOARCH)
		if err != nil {
			message := "Update check failed: " + err.Error()
			a.mainWindow.Update(func() { a.status.Set(message) })
			if manual {
				_, _ = mygo.Dialog.Message(mygo.MessageOptions{
					Type: mygo.MessageError, Title: "Update check failed", Message: err.Error(),
					Buttons: []string{"OK"},
				})
			}
			return
		}
		if !manual {
			a.recordUpdateCheck(configPath)
		}
		if !result.Available {
			if manual {
				a.mainWindow.Update(func() { a.status.Set("ahko is up to date.") })
			}
			return
		}
		a.mainWindow.Update(func() { a.status.Set("Update available: " + result.Manifest.Version) })
		message := "Install ahko " + result.Manifest.Version + "?"
		if result.Manifest.Changelog != "" {
			message += "\n\n" + result.Manifest.Changelog
		}
		answer, err := mygo.Dialog.Message(mygo.MessageOptions{
			Type: mygo.MessageQuestion, Title: "ahko update", Message: message,
			Buttons: []string{"Install", "Later"},
		})
		if err != nil || answer.Button != 0 {
			return
		}
		a.installUpdate(result)
	}()
}

func dueForUpdateCheck(cfg config.Config) bool {
	last := cfg.Extra["update"]["last"]
	if last == "" {
		return true
	}
	checked, err := time.Parse(time.RFC3339, last)
	now := time.Now()
	return err != nil || checked.After(now) || now.Sub(checked) >= 24*time.Hour
}

func (a *application) recordUpdateCheck(path string) {
	a.configMu.Lock()
	if a.configPath != "" {
		path = a.configPath
	}
	next, err := config.Load(path)
	if err == nil {
		if next.Extra == nil {
			next.Extra = make(map[string]map[string]string)
		}
		if next.Extra["update"] == nil {
			next.Extra["update"] = make(map[string]string)
		}
		next.Extra["update"]["last"] = time.Now().UTC().Format(time.RFC3339)
		err = config.Save(path, next)
	}
	a.configMu.Unlock()
	if err == nil {
		a.mainWindow.Update(func() { a.cfg = next })
	}
}
func (a *application) installUpdate(result update.Result) {
	if err := validateUpdateTarget(a.exePath); err != nil {
		a.updateFailure("Update unavailable: " + err.Error())
		return
	}
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Minute)
	defer cancel()
	folder, err := os.MkdirTemp("", "ahko-update-")
	if err != nil {
		a.updateFailure("Could not create update folder: " + err.Error())
		return
	}
	defer os.RemoveAll(folder)
	archive := filepath.Join(folder, "release.zip")
	client := &http.Client{Transport: netproxy.Transport(), Timeout: 5 * time.Minute}
	if err := update.Download(ctx, client, result.Asset, archive); err != nil {
		a.updateFailure("Update download failed: " + err.Error())
		return
	}
	staged := a.exePath + ".new"
	if err := update.ExtractExecutable(archive, staged); err != nil {
		a.updateFailure("Update archive rejected: " + err.Error())
		return
	}
	if err := update.ScheduleReplacement(a.exePath, staged); err != nil {
		_ = os.Remove(staged)
		a.updateFailure("Could not schedule update: " + err.Error())
		return
	}
	a.updateStatus("Update staged. Restarting ahko.")
	mygo.App.Quit()
}

func (a *application) updateStatus(message string) {
	if a.mainWindow != nil {
		a.mainWindow.Update(func() { a.status.Set(message) })
	}
}

func (a *application) updateFailure(message string) {
	a.updateStatus(message)
	_, _ = mygo.Dialog.Message(mygo.MessageOptions{
		Type: mygo.MessageError, Title: "Update failed", Message: message,
		Buttons: []string{"OK"},
	})
}

func validateUpdateTarget(executable string) error {
	if strings.TrimSpace(executable) == "" {
		return errors.New("current executable path is empty")
	}
	if _, err := os.Stat(executable); err != nil {
		return fmt.Errorf("current executable is unavailable: %w", err)
	}
	return nil
}
