# Agent guide

## Project intent

`ahko-go` is a native Go + MyGo rebuild of Nigh/ahko for Windows 10/11 amd64. Preserve the original offset keyboard layout and two-level folder navigation. Do not add an AutoHotkey runtime dependency or modify `Nigh/ahko`.

## Structure

- `cmd/ahko`: process flags, single-instance lock, MyGo startup.
- `internal/app`: windows, settings, tray, scanner orchestration, and updater coordination.
- `internal/scanner`, `internal/config`, `internal/launcher`: pure logic with focused tests.
- `internal/platform/windows`: Win32 hooks, Shell, fullscreen detection, Task Scheduler, UAC. Keep syscall calls here.
- `internal/update`: HTTPS manifest, SemVer, checksums, safe ZIP extraction, Windows replacement/rollback.
- `internal/meta`: app identity and update-feed switch.
- `assets`: embedded icon and Windows manifest inputs.
- `docs`: architecture, parity, build, tests, migration.

## Engineering rules

- Keep MyGo UI updates on the UI thread with `Window.Update`; keep filesystem, network, icon, and Task Scheduler work off it.
- Keep transparent input regions aligned with rendered controls. Test on Windows; a successful cross-build does not prove focus, input pass-through, DPI, tray, or UAC behavior.
- Keep input hooks active only while launcher is visible. Never swallow user input or bypass the Windows secure desktop.
- Preserve unknown INI values and write through same-directory temporary files. Do not overwrite a pre-existing user-config fallback.
- Startup task changes must target only `\ahko-go` and must use UAC for elevated operations. Never modify a developer's startup task during tests.
- Keep update manifest URL empty until a Go-only release feed is verified. Never point it at the original AHK release. Hash checks do not replace signature verification.
- Add tests for pure parser, scanner, state, display, update, and platform-helper logic. Do not claim Windows UI tests unless they ran on a real Windows session.
- Generated `*.syso`, EXE, `dist/`, user settings, logs, caches, and signing secrets stay untracked.
- Keep local `GOAL.md` out of Git. `.gitignore` already excludes it; do not force-add it.

## Commands

```sh
go test ./...
go vet ./...
go run ./cmd/ahko
bash scripts/build.sh
```

On Windows, use `./scripts/build.ps1` for the resource-embedded EXE. See `docs/testing.md` for the desktop acceptance list and `docs/build.md` for the tagged release flow.
