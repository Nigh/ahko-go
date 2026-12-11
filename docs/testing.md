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

## Performance measurement

Measure scanner cost on a fixed 40-target, two-level fixture:

```sh
go test ./internal/scanner -run '^$' -bench '^BenchmarkScan$' -benchmem -benchtime=1s
```

Measured on Windows 10 build 26300, amd64, Go 1.27.3, AMD Ryzen 5 3600: the 40-target/two-level scanner fixture took 388,720 ns/op, 26,585 B/op, and 366 allocs/op. The rebuilt release EXE measured 13,745,664 bytes (13.1 MiB), above the 10 MB goal. These are single-run measurements, not service-level guarantees.

Measure hotkey-to-visible latency, idle CPU, working set, and handle counts on a real Windows session. Use a disposable Watch Folder, repeat show/hide and category changes, and record OS build, DPI, and monitor setup. These desktop measurements remain pending; never infer them from unit tests.

## Windows desktop acceptance

Use a disposable Watch Folder and test on Windows 10/11 amd64. Do not run startup-task tests against a developer's normal login task. Record the OS build, DPI, monitors, and result for each item.

- [ ] App stays in background after launch; no console appears.
- [ ] `Alt+Q` opens launcher.
- [ ] Keyboard layout matches `1 2 3 4 / q w e r / a s d f / z x c v`.
- [ ] Transparent spaces reveal the underlying app.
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
- [ ] Tray menu and fallback More menu work.
- [ ] Config save, legacy INI migration, and Reload preserve settings.
- [ ] Repeated show/hide/category cycles do not grow handles or memory continuously.
- [ ] Task Scheduler enable/disable, moved EXE repair, normal mode, UAC elevation, and UAC cancellation behave correctly.
- [ ] Update installs only after approval; invalid hash/archive, timeout, and failed restart preserve and relaunch the prior EXE.
- [ ] A clean Windows account can run the single EXE without AutoHotkey or developer tools.

The desktop checklist requires actual Windows UI and at least two monitors for mixed-DPI/hotplug tests. Do not report these checks as passed until observed.
