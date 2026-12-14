package app

import (
	"errors"
	"fmt"

	"github.com/Nigh/ahko-go/internal/meta"
	"github.com/egoist/mygo"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func (a *application) settingsView() {
	ui.Watch(func() float64 { return a.scaleDraft.Get() }, func(scale, _ float64) {
		if a.settingsPreview.Peek() && a.mainWindow != nil {
			a.placeLauncher(a.settingsPreviewArea, scale)
			a.updateInputRegion()
		}
	})

	ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(20), s.Gap(12)).Children(func() {
		ui.Row().Style(s.Align(s.Center)).Children(func() {
			ui.Text("ahko Settings").Style(s.FontSize(21), s.FontWeight(s.Semibold))
			ui.Spacer()
			ui.Text("Version "+meta.Version).Style(s.FontSize(12), s.TextColor(s.Palette.TextMuted))
		})
		ui.ScrollView().Style(s.Grow(1), s.MinHeight(0), s.Gap(8), s.Padding(4, 12, 4, 4)).Disabled(a.saving).Children(func() {
			a.launcherSettings()
			ui.Divider()
			a.appearanceSettings()
			ui.Divider()
			if !linuxDesktop {
				a.startupSettings()
			}
		})
		ui.Divider()
		ui.Text(a.status).Style(s.FontSize(12), s.TextColor(s.Palette.Danger), s.MaxLines(3)).
			TooltipTruncated().Hidden(func() bool { return a.status.Get() == "" })
		ui.Row().Style(s.Gap(8), s.Align(s.Center)).Children(func() {
			ui.Button("GitHub project").OnClick(func() { _ = mygo.Shell.OpenPath(meta.Repository) })
			ui.Button("Donate").OnClick(func() { _ = mygo.Shell.OpenPath(meta.Donate) })
			ui.Spacer()
			ui.Button("Cancel").Disabled(a.saving).OnClick(a.cancelSettings)
			ui.PrimaryButton("Save").Disabled(a.saving).OnClick(a.saveSettings)
		})
	})
}

func (a *application) launcherSettings() {
	ui.Text("Launcher").Style(s.FontSize(16), s.FontWeight(s.Semibold))
	ui.Field("Watch Folder", func() {
		ui.Row().Style(s.Gap(8), s.Align(s.Center)).Children(func() {
			ui.TextInput(a.watchDraft).Placeholder("Folder containing shortcuts, files and categories").Style(s.Grow(1), s.MinWidth(0))
			ui.Button("Browse…").OnClick(a.browseWatchFolder)
		})
	})
	ui.Row().Style(s.Gap(16)).Children(func() {
		label := "Global shortcut"
		if linuxDesktop {
			label = "Preferred global shortcut"
		}
		ui.Field(label, func() {
			ui.ShortcutRecorder(a.shortcutDraft).OnRecording(a.shortcutRecording).Validate(func(shortcut ui.KeyShortcut) error {
				if _, err := ahkFromAccelerator(shortcut.Accelerator()); err != nil {
					return errors.New("Use A–Z, 0–9, or F1–F12.")
				}
				return nil
			})
		}).Style(s.Basis(0), s.Grow(1))
		if linuxDesktop {
			return
		}
		ui.Field("Show on display", func() {
			ui.Select(a.showAtDraft, showAtOptions())
		}).Style(s.Basis(0), s.Grow(1))
	})
	if linuxDesktop {
		ui.Text(a.shortcutStatus).Style(s.FontSize(12), s.TextColor(s.Palette.TextMuted))
		return
	}
	ui.Checkbox(a.fullscreenDraft, "Allow launch during full screen")
}

func (a *application) themeSelector() {
	themes := [...]struct{ id, label string }{
		{"simple", "Simple"}, {"sakura", "樱花"}, {"neon", "霓虹"},
		{"cyberpunk", "赛博朋克"}, {"ice", "冰雪"}, {"starry", "星空"},
		{"blueprint", "蓝图"}, {"magical", "魔法少女"}, {"tarot", "塔罗"},
	}
	labels := make([]string, len(themes))
	for i, theme := range themes {
		labels[i] = theme.label
	}
	selected := ui.NewSignal("")
	ui.Watch(a.previewTheme.Get, func(id, _ string) {
		for _, theme := range themes {
			if theme.id == id {
				selected.Set(theme.label)
				return
			}
		}
	})
	ui.Select(selected, labels).Label("Theme").OnChange(func() {
		for _, theme := range themes {
			if theme.label == selected.Peek() {
				a.previewTheme.Set(theme.id)
				return
			}
		}
	})
}

func (a *application) appearanceSettings() {
	ui.Row().Style(s.Gap(12), s.Align(s.Center)).Children(func() {
		ui.Text("Appearance").Style(s.FontSize(16), s.FontWeight(s.Semibold))
		ui.Text("Live preview").Style(s.FontSize(12), s.TextColor(s.Palette.TextMuted))
		ui.Spacer()
		ui.Text("Theme")
		a.themeSelector()
	})
	ui.Row().Style(s.Gap(16), s.Align(s.Start)).Hidden(func() bool { return a.previewTheme.Get() != "simple" }).Children(func() {
		background, border := ui.NewSignal(s.Color{}), ui.NewSignal(s.Color{})
		ui.Watch(a.palette, func(p, _ cardPalette) {
			background.Set(p.background)
			border.Set(p.border)
		})
		appearanceColor("Background", background, a.previewBackground)
		appearanceColor("Border", border, a.previewBorder)
	})
	ui.Row().Style(s.Gap(16)).Children(func() {
		appearanceSlider("Launcher scale", a.scaleDraft, 0.5, 2, 0.01)
		appearanceSlider("Background opacity (%)", a.previewOpacity, 1, 100, 1)
	})
}

func appearanceColor(label string, color *ui.Signal[s.Color], draft *ui.Signal[string]) {
	ui.Row().Style(s.Gap(8), s.Align(s.Center), s.Basis(0), s.Grow(1)).Children(func() {
		ui.Text(label + " color")
		ui.ColorWell(color).Label(label + " palette").Tooltip("Choose a color").OnChange(func() {
			c := color.Peek()
			if c.A == 255 {
				draft.Set(fmt.Sprintf("#%02X%02X%02X", c.R, c.G, c.B))
			} else {
				draft.Set(fmt.Sprintf("#%02X%02X%02X%02X", c.R, c.G, c.B, c.A))
			}
		})
		ui.Button("Reset").Label("Reset " + label).Disabled(func() bool { return draft.Get() == "" }).
			OnClick(func() { draft.Set("") })
	})
}

func appearanceSlider(label string, value *ui.Signal[float64], min, max, step float64) {
	ui.Field(label, func() {
		ui.Row().Style(s.Gap(8), s.Align(s.Center)).Children(func() {
			ui.StepSlider(value, min, max, step).Style(s.Grow(1))
			ui.NumberInput(value, min, max, step).Label(label)
		})
	}).Style(s.Basis(0), s.Grow(1))
}

func (a *application) startupSettings() {
	ui.Text("Startup and updates").Style(s.FontSize(16), s.FontWeight(s.Semibold))
	ui.Row().Style(s.Gap(16), s.Wrap(true)).Children(func() {
		ui.Checkbox(a.autoStartDraft, "Start with Windows").Disabled(func() bool { return !a.startupReady.Get() })
		ui.Checkbox(a.autoStartAdminDraft, "Run startup task as administrator").Disabled(func() bool {
			return !a.startupReady.Get() || !a.autoStartDraft.Get()
		})
	})
	ui.Text("Save to authorize the task once. Windows will start ahko at sign-in without a UAC prompt.").
		Style(s.FontSize(12), s.TextColor(s.Palette.TextMuted)).
		Hidden(func() bool { return !a.autoStartDraft.Get() || !a.autoStartAdminDraft.Get() })
	ui.Row().Style(s.Gap(8), s.Align(s.Center)).Children(func() {
		ui.Checkbox(a.autoUpdateDraft, "Check for updates automatically").Disabled(meta.UpdateManifestURL == "")
		ui.Spacer()
		ui.Button("Check updates").OnClick(func() { a.checkUpdates(true) })
	})
	if meta.UpdateManifestURL == "" {
		ui.Text("Automatic updates need a Go-only release channel.").Style(s.FontSize(12), s.TextColor(s.Palette.TextMuted))
	}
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
	if linuxDesktop || a.saving.Peek() {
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
