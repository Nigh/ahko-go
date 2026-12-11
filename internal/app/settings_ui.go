package app

import (
	"errors"
	"fmt"
	"strings"

	"github.com/Nigh/ahko-go/internal/meta"
	"github.com/egoist/mygo"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func (a *application) settingsView() {
	ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(22), s.Gap(12)).Children(func() {
		ui.Text("ahko Settings").Style(s.FontSize(21), s.FontWeight(s.Semibold))
		ui.Text("Watch Folder").Style(s.FontSize(12), s.FontWeight(s.Semibold))
		ui.Row().Style(s.Gap(8), s.Align(s.Center)).Children(func() {
			ui.TextInput(a.watchDraft).Placeholder("Choose a folder containing shortcuts and files").Label("Watch Folder").Style(s.Grow(1))
			ui.Button("Browse…").OnClick(a.browseWatchFolder)
		})

		ui.ShortcutRecorder(a.shortcutDraft).OnRecording(a.shortcutRecording).Label("Global shortcut").Validate(func(shortcut ui.KeyShortcut) error {
			if _, err := ahkFromAccelerator(shortcut.Accelerator()); err != nil {
				return errors.New("Use A–Z, 0–9, or F1–F12.")
			}
			return nil
		}).Disabled(func() bool { return a.saving.Get() })

		ui.Select(a.showAtDraft, showAtOptions()).Label("Show on display")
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
			ui.TextInput(a.scaleDraft).Label("Launcher scale (0.5–2)").Style(s.Grow(1))
			ui.TextInput(a.opacityDraft).Label("Card opacity (1–100%)").Style(s.Grow(1))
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
