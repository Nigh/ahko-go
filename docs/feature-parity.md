# Feature parity

## Reference baseline

The rebuild uses the original `Nigh/ahko` source and `v1.2.1` release as reference. The inspected release commit is `197ce4743ca5451403e91078d532b5b2d7d40c4d`; inspected default-branch commit is `8b45e6d7e731448d0b2e93c2d2c1d2812cb43c90`. This repository does not modify the original project.

## Mapping

| Original behavior or requirement | Go implementation | Automated coverage | Windows runtime status |
| --- | --- | --- | --- |
| Root items and one category level | `internal/scanner`, `internal/app` | Scanner tests cover two-level scan and empty folders | Requires manual validation |
| 16 items per page and key layout | `scanner.MaxItems`, `launcher.KeyboardLayout` | Scanner and state tests | Requires visual/key validation |
| Explicit keys, deterministic automatic keys, duplicates | `internal/scanner` | Scanner tests | Requires manual key check |
| Name PNG and category `_icon.png` | `internal/scanner`, lazy icon cache in `internal/app` | Scanner tests cover matching | Requires icon rendering check |
| `.lnk`, `.url`, executable, folders, and `.ahk` association | Windows `ShellExecuteExW` | Cross-build only; no Shell integration test | Requires manual validation |
| Transparent, topmost, non-activating launcher | MyGo window options and transparent root | No UI automation | Requires manual focus/alpha check |
| Input holes pass through; outside click hides | MyGo input region plus temporary Windows mouse hook | Windows API compiles; no UI automation | Requires manual hit test |
| Shortcut recorder and AHK modifiers | MyGo recorder plus `internal/config.ParseHotkey` | Parser tests | Requires global-shortcut test |
| Escape, backtick, modifier ignore, key-repeat filter | `internal/app` and `internal/launcher.State` | State/key-edge tests | Requires manual test |
| Display selection, work-area scaling, hotplug | `internal/launcher` and MyGo screen events | Display tests | Mixed-DPI/hotplug needs real monitors |
| Full-screen exclusion | DWM/Win32 bounds plus pure rectangle check | Full-screen logic tests | Games and borderless apps need manual test |
| Legacy `setting.ini`, unknown keys, safe writes | `internal/config`, `internal/app/config_path.go` | Config and migration-copy tests | Read-only folder needs manual test |
| Tray, More menu, settings, Reload, Exit | MyGo tray and native menus | No UI automation | Requires manual validation |
| Task Scheduler startup and elevated mode | `internal/platform/windows` | Task arguments, elevation transitions, and XML decoder tests | Requires manual UAC/task test; no task changes were made during development |
| Update check, checksum, safe archive, rollback | `internal/update` | Version, hash, size, and archive tests | End-to-end release update needs a configured feed and Windows test |
| Single portable Windows EXE with icon/version metadata | Build scripts and version resource | Windows CI builds the resource-embedded EXE; release workflow packages it | Confirm clean-machine launch before release |

## Deliberate safety differences

- The update manifest URL is empty. The old AHK release channel cannot replace this Go executable.
- Automatic updates stay unavailable until the author configures a Go-only feed.
- SHA-256 is checked over HTTPS. The current protocol does not provide a release signature; checksum metadata does not authenticate a compromised release account.
- `.ahk` launches through the user's Windows file association. The launcher does not bundle AutoHotkey.
- Task Scheduler edits target only `\ahko-go` and reject a task owned by another executable.

See [testing.md](testing.md) for the Windows acceptance checklist and [build.md](build.md) for release setup.
