# Architecture

## Runtime boundary

`cmd/ahko` owns process flags and MyGo app startup. `internal/app` owns one launcher window, one settings window, shared config/state, tray, and orchestration. Native UI state changes run through `Window.Update`; folder selection, scanning, ShellExecute, startup-task calls, custom PNG reads, and network updates run off the UI thread. Windows Shell icons use a locked COM worker thread.

| Package | Responsibility |
| --- | --- |
| `internal/scanner` | Deterministic two-level directory scan, category filtering, icon matching, 16-item cap, explicit and automatic keys. |
| `internal/config` | Legacy INI parser, AHK-style shortcut parser, unknown-field preservation, atomic save. |
| `internal/launcher` | Keyboard layout, page state, key-repeat filtering, display selection, scaling, full-screen rectangle logic. |
| `internal/platform/windows` | ShellExecute, COM-threaded Shell icons, foreground/full-screen Win32 APIs, temporary low-level keyboard/mouse hooks, Task Scheduler and UAC. Non-Windows builds expose unsupported-operation stubs. |
| `internal/update` | HTTPS manifest checks, SemVer comparison, bounded download, SHA-256, safe ZIP extraction, replacement and rollback. |
| `internal/app` | MyGo windows, keyboard dispatch, settings transactions, cache lifecycle, tray and updater flow. |
| `assets` | Embedded tray PNG and Windows icon/manifest inputs. |
| `internal/meta` | App identity, repository links, build version and update-feed switch. |

## Launcher lifecycle

1. The process takes MyGo's single-instance lock before creating windows.
2. The app loads portable `setting.ini` or the user-config fallback, scans items and decodes icons. The hidden launcher's first populated frame enables the shortcut and triggers one ready notification.
3. A global shortcut shows one transparent, topmost, non-activating launcher window. The foreground window and monitor are captured before showing it.
4. Temporary low-level hooks run only while the launcher is visible. They forward keys and mouse-down events without swallowing input. Modifier-only keys are ignored; `Esc`, backtick, item keys, unrelated keys, and outside clicks follow the launcher state machine.
5. The OS input region contains only visible cards, title, and gear. Setup previews hover on all 16 slots without launching items.
6. Root folders with targets open as the second-level page. No per-category window is created. Hiding stops hooks and clears key-repeat state.

The launcher keeps MyGo's native window and rendering APIs. Win32 calls stay in `internal/platform/windows`; the cross-platform core receives simple rectangles, points, and input events.

## Settings and persistence

Settings validate the watch folder, shortcut, display number, scale, and opacity before saving. New shortcuts register before the old shortcut is removed. Startup-task changes happen before config persistence; a failed config save rolls the task back. Config writes use a same-directory temporary file, sync, then rename. Unknown legacy INI keys survive round trips.

The portable file remains primary unless the user config fallback already exists or the executable directory/file is not writable. When selecting fallback, the app copies the old portable INI atomically and never overwrites an existing fallback.

## Updates

The update feed is intentionally empty in `internal/meta/meta.go`. The client cannot reach the old AHK release feed. A configured feed must use HTTPS and publish a Go-only ZIP with one root `ahko.exe` asset and SHA-256. Update requests use `mygo/netproxy.Transport()`, which honors environment overrides and the Windows system proxy, including PAC/WPAD. The updater rejects downgrade, malformed hashes, oversized downloads, unsafe ZIP paths, and duplicate executables. Replacement uses a sibling `.new` file, a backup, a helper process, and a startup confirmation token; failed startup restores and restarts the prior binary.

The manifest checksum protects against transfer corruption, not a compromised release account. The official update URL stays disabled until release ownership and trust requirements are reviewed.
