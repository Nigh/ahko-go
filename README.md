# ahko-go

Native Go + MyGo rebuild of [Nigh/ahko](https://github.com/Nigh/ahko). Windows 10/11, amd64. One portable EXE; AutoHotkey is not required to run the launcher. Existing `.ahk` files still need a Windows file association.

[简体中文](README.zh-CN.md)

## Ubuntu GNOME (Wayland, amd64)

Run `bash scripts/install-linux.sh` as your regular user. It installs the binary in `~/.local/libexec/ahko`, a launcher in `~/.local/bin/ahko`, a desktop entry and an icon. The launcher uses a systemd user scope so the portal can identify ahko before GTK connects. Exit any previous instance and start **ahko from the applications menu** so GNOME can identify it. Choose a trusted Watch Folder. Settings live in `$XDG_CONFIG_HOME/ahko-go/setting.ini` (default `~/.config/ahko-go/setting.ini`).

Record a preferred shortcut (default Alt+Q), save and confirm the GNOME prompt. Click the gear to see the actual desktop binding, which may differ. The shortcut toggles the running launcher. If permission is declined, save to retry or launch ahko again to show it. Use the displayed keys, backquote to go back and Esc to dismiss. GNOME controls window placement.

Executable files run directly. Mark trusted `.desktop` entries executable for `gio launch`. Other files and folders use `gio open`. Administrator shortcuts, Windows startup tasks, fullscreen detection and updates are unavailable on Linux.

## Download and run

Tagged releases publish `ahko-windows-amd64.zip` with `ahko.exe` at the archive root. No installer is required. Until the first Go-only release is published, build from source:

```powershell
./scripts/build.ps1
```

Or cross-compile from Linux/macOS:

```sh
bash scripts/build.sh
```

The executable appears at `dist/ahko.exe`. See [build instructions](docs/build.md).

## Watch Folder

Choose a folder containing launch targets and optional category folders:

```text
Watch Folder/
├── [q] Browser.lnk
├── Editor.exe
├── Browser.png
├── _icon.png
└── Tools/
    ├── [1] Terminal.lnk
    ├── Calculator.lnk
    └── _icon.png
```

The launcher scans two levels only. Root folders with launch targets become categories. Category folders show `_icon.png`; target icons use a case-insensitive `<target-stem>.png` beside the target. Windows Shell icons are used when no custom PNG exists. PNG files are icons, not launch targets. Empty categories are hidden.

The launcher shows at most 16 targets per page. Default keys follow `1 2 3 q w e a s d 4 r f z x c v`. Prefix a name with `[q]` to request a key. Explicit keys take priority; duplicate requests get deterministic automatic keys. Items sort by name, case-insensitively.

On Windows, ahko launches items as a standard user by default, even when ahko itself runs as administrator. Only a `+` in the item's or category's leading brackets requests administrator rights. For example, `[q+]Tool.lnk` and `[+]Tools/Tool.lnk` run as administrator, but `[+]Tools/[-q]Tool.lnk` runs as a standard user. A `-` overrides `+`. `[+]` and `[-]` use automatic keys.

Manual Windows launches request UAC elevation unless already elevated. Cancel to continue as a standard user. If Windows cannot provide a standard user token, ahko reports an error instead of launching a standard item as administrator.

For elevated startup, use an administrator account, select **Start with Windows** and **Run startup task as administrator**, save, and approve elevation if prompted. Task Scheduler then starts ahko at sign-in with highest privileges without another UAC prompt. Select only the first option for standard startup. Keep the executable in a fixed location other users cannot modify.

ahko scans the folder, loads icons and draws the hidden launcher's first frame before enabling the shortcut and sending a ready notification. In Setup, hovering highlights even empty slots without activating items.

## Controls

- Default global shortcut: `Alt+Q`. Settings supports Ctrl, Alt, Shift, Windows, A–Z, 0–9, and F1–F12.
- Press an item key or click its card to open it.
- Press `Esc` to hide. Press backtick to return from a category or hide from the root page.
- Any other non-modifier key or outside click hides the launcher.
- Click the title to hide the launcher at root or return to the parent page in a category.
- Settings defaults to Simple. Pick background and border colors from the palettes or enter `#RRGGBB`. Switching to Sakura, Neon, Cyberpunk, Ice, Starry Sky, Blueprint, Magical Girl or Tarot keeps your Simple colors for later.
- Click the gear for Setup. The launcher stays on top and previews all 16 keys, including empty slots. Right-click the gear or use the tray menu for Reload and Exit.

Settings select display 0 (primary), 1–9 (display order), 10 (mouse), or 11 (foreground window). Default is 10 (mouse). Full-screen launch is blocked by default. Window scale adapts to the selected work area.

## Configuration and updates

The app reads legacy `setting.ini` fields and preserves unknown entries. It uses the executable folder when writable; otherwise it copies the portable INI to the user config folder. Once that fallback exists, it remains authoritative.

Automatic updates are disabled until a Go-only release feed is configured. This prevents an old AutoHotkey release from replacing the Go executable. When enabled, update requests honor environment proxies and the Windows system proxy. The updater requires HTTPS, SemVer increase, SHA-256 match, a root-only `ahko.exe` archive, user approval, and rollback confirmation. SHA-256 verifies file integrity; it does not authenticate a release independently of GitHub HTTPS.

See [migration notes](docs/migration.md), [feature status](docs/feature-parity.md), and [testing](docs/testing.md).
