# Testing

## Automated checks

Run from the repository root:

```sh
gofmt -w $(find . -name '*.go' -not -path './.git/*')
CGO_ENABLED=0 go vet ./...
CGO_ENABLED=0 go test ./...
mkdir -p dist
CGO_ENABLED=0 GOOS=windows GOARCH=amd64 go build -trimpath -buildvcs=false -ldflags "-s -w -H windowsgui" -o dist/ahko.exe ./cmd/ahko
```

On Windows PowerShell, use the release build instead of the final shell command:

```powershell
./scripts/build.ps1
```

Tests cover INI parsing/atomic replacement/unknown fields/malformed-config repair, legacy config copy, shortcut syntax and F-key names, Unicode and two-level scanning, 16-item caps, explicit and duplicate keys, icons, empty categories, launcher state and repeat filtering, display selection including taskbar bounds/scaling, maximized-window full-screen exclusion, SemVer, SHA-256 rejection, bounded downloads, and unsafe ZIP rejection. Windows CI compiles the native platform implementation, builds the resource-embedded EXE, and tests Task Scheduler ownership markers, arguments, elevation transitions, XML decoding, and command-line helpers; it does not change the host's real startup task.
The MyGo Native UI tester checks launcher root/category navigation. Scanner tests cover category privileges and `-` overrides. Windows-only tests verify Shell icon extraction at 64×64 and use temporary shortcuts to check standard-user launches, arguments, and stored working directories.

## Performance measurement

Measure scanner cost on a fixed 40-target, two-level fixture:

```sh
go test ./internal/scanner -run '^$' -bench '^BenchmarkScan$' -benchmem -benchtime=1s
```

Measure Shell icon extraction on Windows:

```powershell
go test ./internal/platform/windows -run '^$' -bench '^BenchmarkFileIcon$' -benchmem -benchtime=1s
```

On Windows 11 Pro build 26300, amd64, Go 1.27.3, Ryzen 5 3600: scanner measured 297,143 ns/op, 26,682 B/op, 366 allocs/op; Shell icon extraction measured 7,596,977 ns/op, 1,123,495 B/op, 40 allocs/op; release EXE measured 13,748,224 bytes (13.1 MiB), above the 10 MB goal. An isolated hidden instance used 0.0% CPU over a 5s idle sample, with 114,339,840 bytes working set, 117,772,288 bytes private memory, and 734 handles. Single-run measurements; hotkey latency and repeated-cycle leaks remain unmeasured.

Measure hotkey-to-visible latency and resource growth across repeated show/hide/category cycles on a real Windows session. Current sample records one hidden-process snapshot only; it does not measure hotkey latency or prove leak-free cycles. Use a disposable Watch Folder, record OS build, DPI, and monitor setup.

## Windows desktop acceptance

Use a disposable Watch Folder and test on Windows 10/11 amd64. Do not run startup-task tests against a developer's normal login task. Record the OS build, DPI, monitors, and result for each item.

- [ ] App stays in background after launch; no console appears.
- [ ] `Alt+Q` opens launcher.
- [ ] Keyboard layout matches `1 2 3 4 / q w e r / a s d f / z x c v`.
- [ ] Transparent spaces reveal the underlying app.
- [ ] Both header buttons match the grid's fill, border, corner radius, hover and pressed states. The gap below them matches the gap between rows.
- [ ] In Simple, pick background and border colors, enter HEX and reset each. Preview all eight patterned themes on cards and headers. Switch back to check Simple colors, then check Cancel, Save and Reload.
- [ ] Compare 1% and 100% background opacity. Borders stay visible, no extra outer fill appears, and shortcut keys stay inside the artwork at each scale.
- [ ] Start ahko once normally and once as administrator. In both cases, check Task Manager's Elevated column for copies of a test executable: `[q+]Tool.exe` and `[+]Tools/Tool.exe` should show Yes; `[w-]Tool.exe`, `[e]Tool.exe` and `[+]Tools/[-]Tool.exe` should show No. Cancel an elevation prompt and verify that no fallback process starts.
- [ ] Empty grid spaces pass clicks to the underlying app.
- [ ] Launcher does not activate or steal focus.
- [ ] All explicit and automatic item keys work.
- [ ] Category opens and title/backtick returns.
- [ ] `Esc` hides launcher.
- [ ] Outside click hides launcher.
- [ ] An unrelated non-modifier key hides launcher; modifier-only keys do not.
- [ ] Custom target PNG and category `_icon.png` render.
- [ ] `.lnk` and `.url` targets open; missing `.ahk` association reports a clear error.
- [ ] Holding an F1–F12 global shortcut does not hide the launcher on key repeat.
- [ ] 100%, 125%, 150%, and 200% DPI render without clipping.
- [ ] Mixed-DPI monitors, negative coordinates, hotplug, and small work areas behave correctly.
- [ ] Full-screen games, borderless full-screen apps, maximized windows, desktop, and shell windows follow the setting.
- [ ] Cold start with 16 custom icons. Check that the shortcut activates only after rendering, the first grid is complete and Reload does not repeat the ready notification.
- [ ] In every theme, hover populated and empty preview keys. Check that clicking does not launch items. Close Setup and verify normal hover and activation resume. Right-click the gear to access the tray commands.
- [ ] Config save, legacy INI migration, and Reload preserve settings.
- [ ] Repeated show/hide/category cycles do not grow handles or memory continuously.
- [ ] In a disposable Windows account, accept and cancel manual launch elevation. Check normal and highest-privilege tasks at next sign-in without UAC, moved EXE repair and disabling startup.
- [ ] Update installs only after approval; invalid hash/archive, timeout, and failed restart preserve and relaunch the prior EXE.
- [ ] A clean Windows account can run the single EXE without AutoHotkey or developer tools.

The desktop checklist requires actual Windows UI and at least two monitors for mixed-DPI/hotplug tests. Do not report these checks as passed until observed.
