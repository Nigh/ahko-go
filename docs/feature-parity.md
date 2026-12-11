# Feature parity

## Reference baseline

At 2026-12-11, upstream default branch was `main` at `8b45e6d7e731448d0b2e93c2d2c1d2812cb43c90`; it was also the latest-updated branch. Latest release was `v1.2.1`, commit `197ce4743ca5451403e91078d532b5b2d7d40c4d`, published 2026-12-11. No pull requests were open. The most recently updated non-default branch was `fix/ci-build-tooltip` at `ebf8abac2497b2798b08ea7051e10baddb8562bc` (2026-06-17); other branches were `fix/misfire-mouse-hook` at `9e3ba5622c9c147300464b87a37d77f53da800f2` and `ahk` at `20d5fe4d2440c65834dabae8c1f89bdde2bb9758` (2026-06-17 and 2026-06-15). We used current `main` and latest release as references. This repository does not modify the original project.

## Mapping

| Original behavior or requirement | Go implementation | Automated coverage | Windows runtime status |
| --- | --- | --- | --- |
| Root items and one category level | `internal/scanner`, `internal/app` | Scanner tests cover two-level scan and empty folders | Requires manual validation |
| 16 items per page and key layout | `scanner.MaxItems`, `launcher.KeyboardLayout` | Scanner and state tests | Requires visual/key validation |
| Explicit keys, deterministic automatic keys, duplicates | `internal/scanner` | Scanner tests | Requires manual key check |
| Name PNG and category `_icon.png` | `internal/scanner`, cached custom PNGs and off-thread Windows Shell extraction in `internal/app`/`internal/platform/windows` | Scanner and Windows icon tests | Requires manual icon-rendering check |
| `.lnk`, `.url`, executable, folders, and `.ahk` association | Windows `ShellExecuteExW`; `.lnk` working directory stays with shortcut | Windows integration test verifies `.lnk` arguments and working directory | `.url`, other associations, and missing `.ahk` association still need manual validation |
| Transparent, topmost, non-activating launcher | MyGo window options and transparent root | MyGo Native UI test covers root/category navigation | Requires real-window focus and alpha checks |
| Input holes pass through; outside click hides | MyGo input region plus temporary Windows mouse hook | Windows API compiles; no real-window automation | Requires manual hit test |
| Shortcut recorder and AHK modifiers | MyGo recorder plus `internal/config.ParseHotkey` | Parser tests | Requires global-shortcut test |
| Escape, backtick, modifier ignore, F-key trigger repeat filter | `internal/app` and `internal/launcher.State` | State/key-edge and key-name tests | Requires manual navigation and hotkey test |
| Display selection by monitor bounds, work-area scaling, hotplug | `internal/launcher`, Win32 `MonitorFromWindow` ID, and MyGo DIP bounds | Selector and scaling tests | Mixed-DPI/hotplug needs real monitors |
| Full-screen exclusion | DWM/Win32 bounds, maximized-window state, pure rectangle check | Tests distinguish maximized full-monitor windows | Games and borderless apps need manual test |
| Legacy `setting.ini`, unknown keys, safe writes | `internal/config`, `internal/app/config_path.go` | Config and migration-copy tests | Read-only folder needs manual test |
| Tray, More menu, settings, Reload, Exit | MyGo tray and native menus | No UI automation | Requires manual validation |
| Task Scheduler startup and elevated mode | `internal/platform/windows` | Task marker, arguments, elevation transitions, and XML decoder tests | Requires manual UAC/task test; no task changes were made during development |
| Update check, checksum, safe archive, rollback | `internal/update` | Version, hash, size, and archive tests | End-to-end release update needs a configured feed and Windows test |
| Single portable Windows EXE with icon/version metadata | Build scripts and version resource | Windows CI builds the resource-embedded EXE; release workflow packages it | Confirm clean-machine launch before release |

## Deliberate safety differences

- The update manifest URL is empty. The old AHK release channel cannot replace this Go executable.
- Automatic updates stay unavailable until the author configures a Go-only feed.
- SHA-256 is checked over HTTPS. The current protocol does not provide a release signature; checksum metadata does not authenticate a compromised release account.
- `.ahk` launches through the user's Windows file association. The launcher does not bundle AutoHotkey.
- Task Scheduler edits target only `\ahko-go`; ownership requires `ahko.exe` plus the app-specific action argument.

See [testing.md](testing.md) for the Windows acceptance checklist and [build.md](build.md) for release setup.
