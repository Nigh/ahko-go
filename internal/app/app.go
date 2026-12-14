package app

import (
	"errors"
	"fmt"
	"github.com/Nigh/ahko-go/internal/config"
	"github.com/Nigh/ahko-go/internal/launcher"
	"github.com/Nigh/ahko-go/internal/meta"
	"github.com/Nigh/ahko-go/internal/platform"
	"github.com/Nigh/ahko-go/internal/platform/windows"
	"github.com/Nigh/ahko-go/internal/scanner"
	"github.com/Nigh/ahko-go/internal/update"
	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
	"io/fs"
	"math"
	"os"
	"runtime"
	"strconv"
	"strings"
	"sync"
)

const linuxDesktop = runtime.GOOS == "linux"

const (
	cardWidth   = 128
	cardHeight  = 128
	cardGap     = 8
	stepX       = cardWidth + cardGap
	stepY       = cardHeight + cardGap
	gridX       = 18
	titleY      = 12
	titleHeight = 38
	gridY       = titleY + titleHeight + cardGap
	vkEscape    = 0x1b
	vkBacktick  = 0xc0
)

const (
	settingsMinWidth  = 600
	settingsMinHeight = 420
)

type application struct {
	configMu                  sync.Mutex
	cfg                       config.Config
	configPath                string
	exePath                   string
	rootItems                 []scanner.Item
	state                     launcher.State
	keyEdges                  launcher.KeyEdges
	mainWindow                *mygo.Window
	settingsWindow            *mygo.Window
	tray                      *mygo.Tray
	menu                      *mygo.Menu
	hotkeyAccel               string
	hotkeySpec                config.Hotkey
	hookStop                  func()
	reloadID                  uint64
	quitting                  bool
	ready                     bool
	settingsPreview           *ui.Signal[bool]
	settingsPreviewArea       mygo.Rectangle
	settingsPreviewWasVisible bool
	configErr                 error
	startupReady              *ui.Signal[bool]
	startupLoadID             uint64
	startupOn                 bool
	startupAdmin              bool
	updateBusy                bool
	visualScale               *ui.Signal[float64]
	colors                    *ui.Memo[cardPalette]
	visibleItems              *ui.Signal[[]scanner.Item]
	title                     *ui.Signal[string]
	status                    *ui.Signal[string]
	watchDraft                *ui.Signal[string]
	shortcutDraft             *ui.Signal[ui.KeyShortcut]
	shortcutStatus            *ui.Signal[string]
	shortcutDeclined          bool
	showAtDraft               *ui.Signal[string]
	fullscreenDraft           *ui.Signal[bool]
	autoStartDraft            *ui.Signal[bool]
	autoStartAdminDraft       *ui.Signal[bool]
	autoUpdateDraft           *ui.Signal[bool]
	scaleDraft                *ui.Signal[float64]
	previewBorder             *ui.Signal[string]
	art                       themeCanvases
	previewOpacity            *ui.Signal[float64]
	previewTheme              *ui.Signal[string]
	previewBackground         *ui.Signal[string]
	saving                    *ui.Signal[bool]
	iconSignals               map[string]*ui.Signal[*ui.Bitmap]
}

func Run() error {
	a := newApplication()
	mygo.App.OnSecondInstance(func([]string, string) { a.showLauncher() })
	mygo.App.OnWindowAllClosed(func() {})
	mygo.App.OnBeforeQuit(func(*mygo.QuitEvent) { a.quitting = true })
	mygo.App.OnWillQuit(func(*mygo.QuitEvent) { a.cleanup() })
	mygo.App.WhenReady(a.start)
	return mygo.App.Run()
}

func newApplication() *application {
	defaults := config.Defaults()
	return &application{
		cfg:                 defaults,
		settingsPreview:     ui.NewSignal(false),
		visualScale:         ui.NewSignal(1.0),
		visibleItems:        ui.NewSignalFunc[[]scanner.Item](nil, nil),
		title:               ui.NewSignal(meta.Name),
		status:              ui.NewSignal(""),
		watchDraft:          ui.NewSignal(""),
		shortcutDraft:       ui.NewSignal(ui.KeyShortcut{}),
		shortcutStatus:      ui.NewSignal("Save to request a shortcut from your desktop."),
		showAtDraft:         ui.NewSignal("10 — Mouse display"),
		fullscreenDraft:     ui.NewSignal(false),
		autoStartDraft:      ui.NewSignal(false),
		autoStartAdminDraft: ui.NewSignal(false),
		startupReady:        ui.NewSignal(false),
		autoUpdateDraft:     ui.NewSignal(false),
		scaleDraft:          ui.NewSignal(defaults.Scale),
		previewBorder:       ui.NewSignal(defaults.Border),
		previewOpacity:      ui.NewSignal(float64(defaults.Opacity)),
		previewTheme:        ui.NewSignal(defaults.Theme),
		previewBackground:   ui.NewSignal(defaults.Background),
		saving:              ui.NewSignal(false),
		iconSignals:         make(map[string]*ui.Signal[*ui.Bitmap]),
	}
}

func (a *application) start() {
	a.exePath, _ = os.Executable()
	a.settingsWindow = mygo.NewWindow(mygo.WindowOptions{
		Title: "ahko Settings", Width: 680, Height: 680, MinWidth: settingsMinWidth, MinHeight: settingsMinHeight,
		Hidden: true, Content: ui.View(a.settingsView),
	})
	a.settingsWindow.OnClose(func(e *mygo.CloseEvent) {
		if a.quitting {
			return
		}
		e.PreventDefault()
		a.cancelSettings()
	})
	a.reload(true)
	if token := update.ConfirmationToken(); token != "" {
		a.settingsWindow.Update(func() {
			if err := update.ConfirmReplacement(token); err != nil {
				a.status.Set("Update rollback file could not be removed: " + err.Error())
			}
		})
	}
}

// MyGo draws a hidden window's first frame once. Mount only after the scan
// has populated the grid, so readiness cannot refer to an empty frame.
func (a *application) createLauncher() {
	a.mainWindow = mygo.NewWindow(mygo.WindowOptions{
		Title: meta.Name, Width: launcher.LauncherBaseWidth, Height: launcher.LauncherBaseHeight,
		Hidden: true, Frameless: true, Transparent: true, AlwaysOnTop: true,
		SkipTaskbar: true, DisableFocus: !linuxDesktop, DisableShadow: true, DisableResize: true, DisableMinimize: true,
		Content: ui.View(a.launcherView),
	})
	if linuxDesktop {
		a.mainWindow.OnBlur(a.hideLauncher)
	}
	a.mainWindow.OnClose(func(e *mygo.CloseEvent) {
		if a.quitting {
			return
		}
		e.PreventDefault()
		a.hideLauncher()
	})
	if a.menu == nil {
		a.createTray()
		mygo.Screen.OnDisplaysChanged(a.displaysChanged)
		a.loadStartupStatus()
	}
}

func (a *application) launcherReady(id uint64, initial bool) {
	if a.quitting || id != a.reloadID {
		return
	}
	if err := a.registerCurrentHotkey(); err != nil {
		if linuxDesktop {
			if strings.Contains(err.Error(), "Error.NotAllowed") {
				a.shortcutStatus.Set("Quit ahko and reopen it from the applications menu to request a shortcut.")
			} else {
				a.shortcutStatus.Set("Run ahko again to show it. Shortcut unavailable: " + err.Error())
			}
		} else {
			a.status.Set("Global shortcut could not be registered: " + err.Error())
			a.showSettings()
			return
		}
	}
	if !a.ready {
		a.ready = true
		if linuxDesktop && initial {
			a.showLauncher()
		}
		n := mygo.NewNotification(mygo.NotificationOptions{
			ID: "launcher-ready", Title: meta.Name, Body: "Launcher ready.",
		})
		go func() {
			if err := n.Show(); err != nil {
				a.settingsWindow.Update(func() { a.status.Set("Ready notification failed: " + err.Error()) })
			}
		}()
	}
}

func (a *application) cleanup() {
	a.stopHooks()
	if a.hotkeyAccel != "" {
		mygo.GlobalShortcut.Unregister(a.hotkeyAccel)
		a.hotkeyAccel = ""
	}
	if a.tray != nil {
		a.tray.Destroy()
		a.tray = nil
	}
}

func (a *application) writeConfigAt(path string, next config.Config) (string, error) {
	a.configMu.Lock()
	defer a.configMu.Unlock()
	return saveConfigAt(path, next)
}

func (a *application) registerCurrentHotkey() error {
	accel, spec, err := acceleratorFromAHK(a.cfg.Hotkey)
	if err != nil {
		return err
	}
	if a.hotkeyAccel == accel && !a.shortcutDeclined {
		return nil
	}
	var opts mygo.GlobalShortcutOptions
	if linuxDesktop {
		// Replace the portal session only after the new preference is saved.
		if a.hotkeyAccel != "" {
			mygo.GlobalShortcut.Unregister(a.hotkeyAccel)
			a.hotkeyAccel = ""
		}
		a.shortcutDeclined = false
		a.shortcutStatus.Set("Requested " + accel + ". Your desktop may ask for confirmation.")
		opts.Description = "Show or hide ahko"
		opts.OnKeys = a.shortcutBound
	}
	if err := mygo.GlobalShortcut.RegisterWith(accel, opts, a.onHotkey); err != nil {
		return err
	}
	if a.hotkeyAccel != "" {
		mygo.GlobalShortcut.Unregister(a.hotkeyAccel)
	}
	a.hotkeyAccel, a.hotkeySpec = accel, spec
	return nil
}

func (a *application) shortcutBound(keys string) {
	a.shortcutDeclined = keys == ""
	if a.shortcutDeclined {
		a.shortcutStatus.Set("No shortcut assigned. Save to retry, or run ahko again to show it.")
		return
	}
	a.shortcutStatus.Set("Desktop shortcut: " + keys)
}

func acceleratorFromAHK(raw string) (string, config.Hotkey, error) {
	spec, err := config.ParseHotkey(raw)
	if err != nil {
		return "", config.Hotkey{}, err
	}
	mods := strings.Split(spec.Modifiers, "+")
	for i, mod := range mods {
		if mod == "Win" {
			mods[i] = "Super"
		}
	}
	prefix := strings.Join(mods, "+")
	if prefix != "" {
		prefix += "+"
	}
	return prefix + spec.Key, spec, nil
}

func ahkFromAccelerator(accel string) (string, error) {
	parts := strings.Split(accel, "+")
	if len(parts) == 0 {
		return "", errors.New("empty shortcut")
	}
	var modifiers strings.Builder
	for _, part := range parts[:len(parts)-1] {
		switch part {
		case "Ctrl":
			modifiers.WriteByte('^')
		case "Alt":
			modifiers.WriteByte('!')
		case "Shift":
			modifiers.WriteByte('+')
		case "Super":
			modifiers.WriteByte('#')
		default:
			return "", fmt.Errorf("unsupported shortcut modifier %q", part)
		}
	}
	key := parts[len(parts)-1]
	spec, err := config.ParseHotkey(modifiers.String() + key)
	if err != nil {
		return "", err
	}
	return spec.AHK(), nil
}

func (a *application) onHotkey() {
	if a.settingsPreview.Peek() {
		return
	}
	if a.state.Visible {
		a.hideLauncher()
		return
	}
	a.showLauncher()
}

func (a *application) reload(initial bool) {
	if !initial {
		if a.configPath == "" {
			a.showSettings()
			return
		}
		a.loadStartupStatus()
	}
	a.reloadID++
	id, path := a.reloadID, a.configPath
	iconSize := iconPixelSize()
	go func() {
		if initial {
			var err error
			path, err = resolveConfigPath()
			if err != nil {
				a.settingsWindow.Update(func() {
					a.status.Set("Cannot choose configuration folder: " + err.Error())
					a.createLauncher()
					a.showSettings()
				})
				return
			}
		}
		cfg, err := config.Load(path)
		if errors.Is(err, fs.ErrNotExist) {
			cfg, err = config.Defaults(), nil
		}
		if err != nil {
			a.settingsWindow.Update(func() {
				if id == a.reloadID {
					if initial {
						a.configPath, a.configErr = path, err
						a.createLauncher()
					}
					a.status.Set("Configuration could not be read: " + err.Error())
					a.showSettings()
				}
			})
			return
		}
		if cfg.AutoStartAdmin && !cfg.AutoStart {
			cfg.AutoStartAdmin = false
		}
		var items []scanner.Item
		var icons map[string]*ui.Bitmap
		var scanErr error
		if cfg.WatchFolder == "" {
			scanErr = errors.New("Watch Folder is not configured")
		} else {
			items, scanErr = scanner.Scan(cfg.WatchFolder)
			if scanErr == nil {
				icons = preloadIcons(items, iconSize)
			}
		}
		a.settingsWindow.Update(func() {
			if id != a.reloadID || a.quitting {
				return
			}
			oldCfg := a.cfg
			a.cfg = cfg
			if initial {
				a.configPath = path
			}
			a.configErr = nil
			if a.ready && !linuxDesktop {
				if err := a.registerCurrentHotkey(); err != nil {
					a.cfg = oldCfg
					a.status.Set("Global shortcut could not be registered: " + err.Error())
					return
				}
			}
			if !a.settingsPreview.Peek() {
				a.resetAppearance()
			}
			a.iconSignals = make(map[string]*ui.Signal[*ui.Bitmap], len(icons))
			for path, bitmap := range icons {
				a.iconSignals[path] = ui.NewSignal(bitmap)
			}
			a.replaceRootItems(items)
			if initial {
				a.createLauncher()
			}
			if scanErr != nil {
				a.status.Set(scanErr.Error())
				if initial || cfg.WatchFolder != "" {
					a.showSettings()
				}
			} else {
				a.status.Set("")
				if !a.ready {
					if !initial {
						// First successful scan after Setup: discard its preview frame.
						a.mainWindow.Destroy()
						a.createLauncher()
					}
					a.mainWindow.OnReadyToShow(func() { a.launcherReady(id, initial) })
					_, foregroundID := windows.Foreground()
					if !a.positionLauncher(foregroundID) {
						a.showSettings()
					} else if a.settingsPreview.Peek() {
						a.mainWindow.ShowInactive()
					}
				} else if linuxDesktop {
					a.launcherReady(id, false)
				}
			}
			if a.state.Visible {
				a.updateInputRegion()
			}
			if !linuxDesktop && cfg.AutoUpdate {
				a.checkUpdates(false)
			}
		})
	}()
}

// Saving Setup rescans the folder. The open category may have moved or disappeared.
func (a *application) replaceRootItems(items []scanner.Item) {
	category := a.state.Category
	a.state.Category = -1
	if category >= 0 && category < len(a.rootItems) {
		path := a.rootItems[category].Path
		for i := range items {
			if items[i].Directory && items[i].Path == path {
				a.state.Category = i
				break
			}
		}
	}
	a.rootItems = items
	a.refreshPage()
}

func (a *application) refreshPage() {
	if a.state.Category < 0 {
		a.title.Set(meta.Name)
		a.visibleItems.Set(a.rootItems)
		return
	}
	if a.state.Category >= len(a.rootItems) {
		a.state.Category = -1
		a.title.Set(meta.Name)
		a.visibleItems.Set(a.rootItems)
		return
	}
	category := a.rootItems[a.state.Category]
	a.title.Set(category.Name)
	a.visibleItems.Set(category.Children)
}

func (a *application) showLauncher() {
	if a.settingsPreview.Peek() {
		a.showSettings()
		return
	}
	if a.mainWindow == nil || !a.ready {
		return
	}
	hwnd, foregroundID := windows.Foreground()
	if !a.cfg.Fullscreen && windows.IsFullscreen(hwnd) {
		return
	}
	a.state.Show()
	a.keyEdges = launcher.KeyEdges{}
	a.refreshPage()
	if !a.positionLauncher(foregroundID) {
		a.hideLauncher()
		return
	}
	a.presentLauncher()
}

func (a *application) hideLauncher() {
	if a.settingsPreview.Peek() {
		return
	}
	a.state.Escape()
	a.stopHooks()
	if a.mainWindow != nil {
		a.mainWindow.Hide()
	}
}

func (a *application) stopHooks() {
	if a.hookStop != nil {
		a.hookStop()
		a.hookStop = nil
	}
	a.keyEdges = launcher.KeyEdges{}
}

func (a *application) positionLauncher(foregroundID int64) bool {
	displays := mygo.Screen.Displays()
	if len(displays) == 0 {
		a.status.Set("No display is available.")
		return false
	}
	rects := make([]launcher.Rect, len(displays))
	primary, foregroundIndex := -1, -1
	for i, d := range displays {
		bounds := d.Bounds
		if bounds.Width <= 0 || bounds.Height <= 0 {
			bounds = d.WorkArea
		}
		rects[i] = launcher.Rect{X: bounds.X, Y: bounds.Y, Width: bounds.Width, Height: bounds.Height}
		if d.Primary {
			primary = i
		}
		if foregroundID != 0 && d.ID == foregroundID {
			foregroundIndex = i
		}
	}
	cursor := mygo.Screen.CursorScreenPoint()
	mouse := launcher.Point{X: cursor.X, Y: cursor.Y}
	index := launcher.SelectDisplay(a.cfg.ShowAt, rects, primary, mouse, foregroundIndex)
	if index < 0 {
		a.status.Set("No usable display is available.")
		return false
	}
	d := displays[index]
	area := d.WorkArea
	if area.Width <= 0 || area.Height <= 0 {
		area = d.Bounds
	}
	requestedScale := a.cfg.Scale
	if a.settingsPreview.Peek() {
		width, height := a.settingsWindow.Size()
		var settings mygo.Rectangle
		area, settings = previewLayout(area, width, height)
		a.settingsPreviewArea = area
		a.settingsWindow.SetBounds(settings)
		requestedScale = a.scaleDraft.Peek()
	}
	a.placeLauncher(area, requestedScale)
	return true
}

// Keep Setup out of the topmost preview. Stack them on tall displays.
func previewLayout(area mygo.Rectangle, width, height int) (mygo.Rectangle, mygo.Rectangle) {
	width = min(width, area.Width)
	height = min(height, area.Height)
	sideWidth := min(width, max(settingsMinWidth, area.Width-cardGap-launcher.LauncherBaseWidth/2))
	stackHeight := min(height, max(settingsMinHeight, area.Height-cardGap-launcher.LauncherBaseHeight/2))
	left, above := area.Width-sideWidth-cardGap, area.Height-stackHeight-cardGap
	if left*launcher.LauncherBaseHeight >= above*launcher.LauncherBaseWidth {
		area.Width = max(1, left)
		return area, mygo.Rectangle{X: area.X + left + cardGap, Y: area.Y + (area.Height-height)/2, Width: sideWidth, Height: height}
	}
	area.Height = max(1, above)
	return area, mygo.Rectangle{X: area.X + (area.Width-width)/2, Y: area.Y + above + cardGap, Width: width, Height: stackHeight}
}

func (a *application) placeLauncher(area mygo.Rectangle, requestedScale float64) {
	scale := launcher.LauncherScale(launcher.Rect{Width: area.Width, Height: area.Height}, requestedScale)
	width := int(float64(launcher.LauncherBaseWidth) * scale)
	height := int(float64(launcher.LauncherBaseHeight) * scale)
	x := area.X + (area.Width-width)/2
	y := area.Y + (area.Height-height)/2
	a.visualScale.Set(scale)
	a.mainWindow.SetBounds(mygo.Rectangle{X: x, Y: y, Width: width, Height: height})
}

func (a *application) displaysChanged() {
	if a.mainWindow == nil {
		return
	}
	if a.state.Visible {
		_, foregroundID := windows.Foreground()
		if !a.positionLauncher(foregroundID) {
			a.hideLauncher()
			return
		}
		a.updateInputRegion()
	}
}

func (a *application) presentLauncher() {
	if linuxDesktop {
		a.mainWindow.Show()
		a.mainWindow.Focus()
	} else {
		a.mainWindow.ShowInactive()
		a.startHooks()
	}
	a.updateInputRegion()
}

func (a *application) startHooks() {
	if a.hookStop != nil {
		return
	}
	stop, err := windows.StartInputHooks(func(event windows.InputEvent) {
		a.mainWindow.Update(func() { a.handleInput(event) })
	})
	if err != nil {
		a.status.Set("Keyboard navigation is unavailable: " + err.Error())
		return
	}
	a.hookStop = stop
}

func (a *application) handleInput(event windows.InputEvent) {
	if a.settingsPreview.Peek() || !a.state.Visible {
		return
	}
	if event.Mouse {
		if !windows.IsWindowAt(a.mainWindow.NativeHandle(), event.MouseX, event.MouseY) {
			a.hideLauncher()
		}
		return
	}
	keyID := fmt.Sprint(event.Key)
	if event.KeyUp {
		a.keyEdges.Release(keyID)
		return
	}
	if isModifierKey(event.Key) || !a.keyEdges.Down(keyID) {
		return
	}
	if a.matchesHotkey(event.Key, event.Modifiers) {
		return
	}
	switch event.Key {
	case vkEscape:
		a.hideLauncher()
		return
	case vkBacktick:
		a.backOrHide()
		return
	}
	a.activateKey(keyName(event.Key))
}

func (a *application) backOrHide() {
	if a.settingsPreview.Peek() {
		return
	}
	a.state.Back()
	if !a.state.Visible {
		a.hideLauncher()
	} else {
		a.refreshPage()
		a.updateInputRegion()
	}
}

func (a *application) activateKey(key string) {
	for _, item := range a.visibleItems.Peek() {
		if item.Key == key {
			a.activate(item)
			return
		}
	}
	a.hideLauncher()
}

func (a *application) matchesHotkey(key, modifiers uint32) bool {
	if !strings.EqualFold(keyName(key), a.hotkeySpec.Key) {
		return false
	}
	var want uint32
	for _, mod := range strings.Split(a.hotkeySpec.Modifiers, "+") {
		switch mod {
		case "Ctrl":
			want |= 1
		case "Alt":
			want |= 2
		case "Shift":
			want |= 4
		case "Win":
			want |= 8
		}
	}
	return want == modifiers
}

func isModifierKey(key uint32) bool {
	switch key {
	case 0x10, 0x11, 0x12, 0x5b, 0x5c, 0xa0, 0xa1, 0xa2, 0xa3, 0xa4, 0xa5:
		return true
	default:
		return false
	}
}

func keyName(key uint32) string {
	switch {
	case key >= 'A' && key <= 'Z':
		return strings.ToLower(string(rune(key)))
	case key >= '0' && key <= '9':
		return string(rune(key))
	case key >= 0x70 && key <= 0x7b:
		return fmt.Sprintf("F%d", key-0x6f)
	case key == vkBacktick:
		return "`"
	default:
		return ""
	}
}

func (a *application) activate(item scanner.Item) {
	if a.settingsPreview.Peek() {
		return
	}
	if a.state.Category < 0 && item.Directory {
		for i := range a.rootItems {
			if a.rootItems[i].Path == item.Path {
				a.state.Enter(i)
				a.refreshPage()
				a.updateInputRegion()
				return
			}
		}
	}
	a.hideLauncher()
	path, name, privilege := item.Path, item.Name, item.Privilege
	go func() {
		if err := platform.Launch(path, privilege); err != nil {
			a.mainWindow.Update(func() { a.showLaunchError(name, err) })
		}
	}()
}

func (a *application) showLaunchError(name string, err error) {
	_, _ = mygo.Dialog.Message(mygo.MessageOptions{
		Type: mygo.MessageError, Title: "Cannot open " + name,
		Message: err.Error(), Buttons: []string{"OK"},
	})
}

func (a *application) loadStartupStatus() {
	if linuxDesktop || a.saving.Peek() {
		return
	}
	a.startupLoadID++
	id, path := a.startupLoadID, a.exePath
	a.startupReady.Set(false)
	go func() {
		enabled, elevated, err := windows.StartupStatus(path)
		a.settingsWindow.Update(func() {
			if id != a.startupLoadID {
				return
			}
			if err != nil {
				a.status.Set("Startup task status: " + err.Error())
				return
			}
			a.startupOn, a.startupAdmin = enabled, elevated
			a.startupReady.Set(true)
			if a.settingsPreview.Peek() {
				a.autoStartDraft.Set(enabled)
				a.autoStartAdminDraft.Set(elevated)
			}
		})
	}()
}

func (a *application) saveSettings() {
	if a.saving.Peek() {
		return
	}
	watchFolder := strings.TrimSpace(a.watchDraft.Get())
	if watchFolder == "" {
		a.status.Set("Choose an existing Watch Folder.")
		return
	}
	rawHotkey, err := ahkFromAccelerator(a.shortcutDraft.Get().Accelerator())
	if err != nil {
		a.status.Set("Record a shortcut using A–Z, 0–9, or F1–F12.")
		return
	}
	hotkey, _, err := acceleratorFromAHK(rawHotkey)
	if err != nil {
		a.status.Set(err.Error())
		return
	}
	showAt, err := parseShowAt(a.showAtDraft.Get())
	if err != nil {
		a.status.Set(err.Error())
		return
	}
	scale := a.scaleDraft.Get()
	if math.IsNaN(scale) || math.IsInf(scale, 0) || scale < 0.5 || scale > 2 {
		a.status.Set("Scale must be between 0.5 and 2.")
		return
	}
	opacity := a.previewOpacity.Get()
	if math.IsNaN(opacity) || math.IsInf(opacity, 0) || math.Trunc(opacity) != opacity || opacity < 1 || opacity > 100 {
		a.status.Set("Opacity must be between 1 and 100.")
		return
	}
	next := a.cfg
	next.Theme = a.previewTheme.Get()
	next.Background = a.previewBackground.Get()
	next.Border = a.previewBorder.Get()
	if err := config.ValidateAppearance(next.Theme, next.Background, next.Border); err != nil {
		a.status.Set(err.Error())
		return
	}
	next.WatchFolder = watchFolder
	next.Hotkey = rawHotkey
	next.ShowAt = showAt
	next.Fullscreen = a.fullscreenDraft.Get()
	next.AutoStart = a.autoStartDraft.Get()
	next.AutoStartAdmin = next.AutoStart && a.autoStartAdminDraft.Get()
	next.AutoUpdate = a.autoUpdateDraft.Get()
	next.Scale = scale
	next.Opacity = uint8(opacity)
	if err := a.applySettings(next, hotkey); err != nil {
		a.status.Set(err.Error())
	}
}

func parseShowAt(value string) (int, error) {
	value = strings.TrimSpace(value)
	if i := strings.Index(value, " — "); i >= 0 {
		value = value[:i]
	}
	n, err := strconv.Atoi(value)
	if err != nil || n < 0 || n > 11 {
		return 0, errors.New("Choose a display option from 0 to 11.")
	}
	return n, nil
}

func (a *application) showSettings() {
	if a.settingsPreview.Peek() {
		if a.settingsWindow != nil {
			if a.settingsWindow.IsMinimized() {
				a.settingsWindow.Restore()
			}
			a.settingsWindow.Show()
		}
		return
	}
	a.settingsPreviewWasVisible = a.state.Visible
	a.beginSettings()
	// Enter preview before Setup takes focus: a blur must not dismiss the launcher.
	a.settingsPreview.Set(true)
	a.stopHooks()
	if !a.state.Visible {
		a.state.Show()
		a.refreshPage()
	}
	if a.mainWindow != nil {
		_, foregroundID := windows.Foreground()
		a.positionLauncher(foregroundID)
		a.updateInputRegion()
		a.mainWindow.ShowInactive()
		a.settingsWindow.Show()
		a.loadStartupStatus()
	}
}

func (a *application) closeSettingsPreview() {
	if !a.settingsPreview.Peek() {
		return
	}
	if a.settingsWindow != nil {
		a.settingsWindow.Hide()
	}
	a.settingsPreview.Set(false)
	if !a.settingsPreviewWasVisible {
		a.hideLauncher()
	} else if a.mainWindow != nil {
		_, foregroundID := windows.Foreground()
		if a.positionLauncher(foregroundID) {
			a.presentLauncher()
		} else {
			a.hideLauncher()
		}
	}
	a.settingsPreviewWasVisible = false
}

func (a *application) resetAppearance() {
	a.previewOpacity.Set(float64(a.cfg.Opacity))
	a.previewTheme.Set(a.cfg.Theme)
	a.previewBackground.Set(a.cfg.Background)
	a.previewBorder.Set(a.cfg.Border)
}

func (a *application) beginSettings() {
	a.watchDraft.Set(a.cfg.WatchFolder)
	accel, _, err := acceleratorFromAHK(a.cfg.Hotkey)
	if err == nil {
		shortcut, parseErr := ui.ParseKeyShortcut(accel)
		if parseErr == nil {
			a.shortcutDraft.Set(shortcut)
		}
	}
	a.showAtDraft.Set(showAtLabel(a.cfg.ShowAt))
	a.fullscreenDraft.Set(a.cfg.Fullscreen)
	a.autoStartDraft.Set(a.cfg.AutoStart)
	a.autoStartAdminDraft.Set(a.cfg.AutoStartAdmin)
	if a.startupReady.Get() {
		a.autoStartDraft.Set(a.startupOn)
		a.autoStartAdminDraft.Set(a.startupAdmin)
	}
	a.autoUpdateDraft.Set(a.cfg.AutoUpdate)
	a.scaleDraft.Set(a.cfg.Scale)
	a.resetAppearance()
	if a.configErr != nil {
		a.status.Set("Configuration could not be read: " + a.configErr.Error())
	}
}

func showAtLabel(value int) string {
	if value == 0 {
		return "0 — Primary display"
	}
	if value >= 1 && value <= 9 {
		return fmt.Sprintf("%d — Display %d", value, value)
	}
	if value == 10 {
		return "10 — Mouse display"
	}
	if value == 11 {
		return "11 — Foreground display"
	}
	return "10 — Mouse display"
}

func (a *application) cancelSettings() {
	if a.saving.Peek() {
		return
	}
	a.beginSettings()
	a.status.Set("")
	a.closeSettingsPreview()
}

func (a *application) reloadTray() { a.reload(false) }

func (a *application) exit() { mygo.App.Quit() }
