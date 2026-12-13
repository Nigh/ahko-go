package app

import (
	"errors"
	"fmt"
	"strings"

	"github.com/Nigh/ahko-go/internal/meta"
	"github.com/Nigh/ahko-go/internal/platform/windows"
	"github.com/egoist/mygo"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func (a *application) settingsView() {
	ui.Watch(func() float64 { return a.scaleDraft.Get() }, func(scale, _ float64) {
		if a.settingsWindow != nil && a.settingsWindow.IsVisible() {
			_, foregroundID := windows.Foreground()
			a.positionLauncherAtScale(foregroundID, scale)
		}
	})
	ui.Watch(func() float64 { return a.opacityDraft.Get() }, func(opacity, _ float64) {
		if a.settingsWindow != nil && a.settingsWindow.IsVisible() {
			a.previewOpacity.Set(opacity)
		}
	})
	ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(22), s.Gap(12)).Children(func() {
		ui.Text("ahko Settings").Style(s.FontSize(21), s.FontWeight(s.Semibold))
		ui.Field("Watch Folder", func() {
			ui.Row().Style(s.Gap(8), s.Align(s.Center)).Children(func() {
				ui.TextInput(a.watchDraft).Placeholder("Choose a folder containing shortcuts and files").Style(s.Grow(1))
				ui.Button("Browse…").OnClick(a.browseWatchFolder)
			})
		}).Description("Folder scanned for shortcuts, files, and category folders.")

		ui.Field("Global shortcut", func() {
			ui.ShortcutRecorder(a.shortcutDraft).OnRecording(a.shortcutRecording).Validate(func(shortcut ui.KeyShortcut) error {
				if _, err := ahkFromAccelerator(shortcut.Accelerator()); err != nil {
					return errors.New("Use A–Z, 0–9, or F1–F12.")
				}
				return nil
			}).Disabled(func() bool { return a.saving.Get() })
		}).Description("Shortcut that opens or closes the launcher.")

		ui.Field("Show on display", func() {
			ui.Select(a.showAtDraft, showAtOptions())
		}).Description("Selects the display used when launcher opens.")
		ui.Checkbox(a.fullscreenDraft, "Allow launch during full screen")
		ui.Checkbox(a.autoStartDraft, "Start with Windows").Disabled(func() bool {
			return a.saving.Get() || !a.startupReady.Get()
		})
		ui.Show(func() bool { return a.autoStartDraft.Get() }, func() {
			ui.Checkbox(a.autoStartAdminDraft, "Run startup task as administrator").Disabled(func() bool {
				return a.saving.Get() || !a.startupReady.Get()
			})
		})
		ui.Checkbox(a.autoUpdateDraft, "Check for updates automatically").Disabled(func() bool { return meta.UpdateManifestURL == "" })
		ui.Show(func() bool { return meta.UpdateManifestURL == "" }, func() {
			ui.Text("Automatic updates need a Go-only release channel.").Style(s.FontSize(11), s.TextColor(s.Palette.TextMuted))
		})

		ui.Row().Style(s.Gap(10), s.Align(s.Center)).Children(func() {
			ui.Field("Launcher scale", func() {
				ui.Row().Style(s.Gap(8), s.Align(s.Center)).Children(func() {
					ui.StepSlider(a.scaleDraft, 0.5, 2, 0.01).Style(s.Grow(1))
					ui.NumberInput(a.scaleDraft, 0.5, 2, 0.01).Style(s.Width(100))
				})
			}).Description("Changes launcher size from 0.5 to 2; preview updates immediately.").Style(s.Grow(1))
			ui.Field("Card opacity", func() {
				ui.Row().Style(s.Gap(8), s.Align(s.Center)).Children(func() {
					ui.StepSlider(a.opacityDraft, 1, 100, 1).Style(s.Grow(1))
					ui.NumberInput(a.opacityDraft, 1, 100, 1).Style(s.Width(100))
				})
			}).Description("Changes card opacity from 1% to 100%; preview updates immediately.").Style(s.Grow(1))
		})

		ui.Text(fmt.Sprintf("Version %s", meta.Version)).Style(s.FontSize(12), s.TextColor(s.Palette.TextMuted))
		ui.Row().Style(s.Gap(8)).Children(func() {
			ui.Button("GitHub project").OnClick(func() { _ = mygo.Shell.OpenPath(meta.Repository) })
			ui.Button("Donate").OnClick(func() { _ = mygo.Shell.OpenPath(meta.Donate) })
			ui.Button("Check updates").OnClick(func() { a.checkUpdates(true) })
		})
		ui.Show(func() bool { return strings.TrimSpace(a.status.Get()) != "" }, func() {
			ui.Text(a.status).Style(s.FontSize(12), s.TextColor(s.Palette.Danger))
		})
		ui.Row().Style(s.Gap(8), s.Justify(s.End)).Children(func() {
			ui.Button("Cancel").Disabled(func() bool { return a.saving.Get() }).OnClick(a.cancelSettings)
			ui.Button("Save").Disabled(func() bool { return a.saving.Get() }).OnClick(a.saveSettings)
		})
	})
}

func showAtOptions() []string {
	options := make([]string, 0, 12)
	options = append(options, "0 — Primary display")
	for display := 1; display <= 9; display++ {
		options = append(options, fmt.Sprintf("%d — Display %d", display, display))
	}
	return append(options, "10 — Mouse display", "11 — Foreground display")
}

func (a *application) browseWatchFolder() {
	go func() {
		paths, err := mygo.Dialog.Open(mygo.OpenDialogOptions{
			Parent: a.settingsWindow, Title: "Choose Watch Folder", DefaultPath: a.watchDraft.Peek(), Directory: true,
		})
		a.settingsWindow.Update(func() {
			if err != nil {
				a.status.Set("Folder selection failed: " + err.Error())
			} else if len(paths) > 0 {
				a.watchDraft.Set(paths[0])
			}
		})
	}()
}

func (a *application) shortcutRecording(recording bool) {
	if a.saving.Peek() {
		return
	}
	if recording {
		if a.hotkeyAccel != "" {
			mygo.GlobalShortcut.Unregister(a.hotkeyAccel)
		}
		return
	}
	if a.hotkeyAccel != "" {
		if err := mygo.GlobalShortcut.Register(a.hotkeyAccel, a.onHotkey); err != nil {
			a.status.Set("Could not restore current global shortcut: " + err.Error())
		}
	}
}
