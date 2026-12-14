# Migration from original ahko

## Configuration

The app reads the original INI sections and keeps unrecognized values:

| Legacy field | Go setting |
| --- | --- |
| `[dir] path` | Watch Folder |
| `[hotkey] key` | Global shortcut, with `^`, `!`, `+`, and `#` for Ctrl, Alt, Shift, and Windows |
| `[hotkey] fullscreen` | Allow launch during full-screen apps |
| `[settings] showat` | Display 0–11 |
| `[settings] autostart` | Task Scheduler startup |
| `[settings] autostart_admin` | Elevated startup task |
| `[settings] scale` | Launcher scale; defaults to `1` |
| `[settings] opacity` | Background opacity only; settings accept 1–100 and default to `86`. Borders keep their own alpha. |
| `[settings] theme` | `simple` (default), `sakura`, `neon`, `cyberpunk`, `ice`, `starry`, `blueprint`, `magical` or `tarot`. Old Dark, Light, Ocean and Forest presets load as Simple with their colors. |
| `[settings] background`, `[settings] border` | Optional `#RRGGBB` or `#RRGGBBAA` colors for Simple cards and header buttons. Clear either to restore its default. |
| `[update] autoupdate` | Automatic update preference; feed remains disabled until configured |
| `[update] ver`, `last`, `mirror` | Preserved as unknown legacy values; never used to select an AHK download |

The app prefers `setting.ini` beside the EXE when the folder and file are writable. If not, it copies the existing INI without changing the original to the user config fallback (`%AppData%/ahko-go/setting.ini`). An existing fallback stays authoritative on later launches. To switch back to a portable INI, back up and remove the fallback file first.

Malformed configuration does not get silently overwritten at startup. Settings show the read error; saving a corrected configuration replaces it atomically.

## Launch targets

The launcher uses Windows Shell associations for `.lnk`, `.url`, executables, files, and folders. AutoHotkey is not bundled. Install AutoHotkey or assign a valid Windows `.ahk` association if those scripts must launch.

## Startup task

The new app manages only `\ahko-go`. It does not delete or rewrite the original project's startup task. Ownership requires the `ahko.exe` command plus the app-specific `--ahko-startup-task` argument. Save settings after moving `ahko.exe` to repair its path. Authorize elevated startup when saving; scheduled sign-ins do not prompt again.

## Updates

The old updater may serve AHK binaries. The Go app has no default manifest URL and never queries that channel. The owner must publish a Go-only release and configure the new update URL before enabling automatic updates. The current SHA-256 protocol has no public-key signature; do not treat checksums as publisher authentication.
