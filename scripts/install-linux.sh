#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/.."

data="${XDG_DATA_HOME:-$HOME/.local/share}"
entry="$data/applications/ahko.desktop"
bin="$HOME/.local/bin/ahko"
if [[ $bin == *['"$`%\']* || $bin == *$'\n'* ]]; then
    echo "Unsupported character in desktop executable path" >&2
    exit 1
fi
go build -o dist/ahko ./cmd/ahko
install -Dm755 dist/ahko "$HOME/.local/libexec/ahko"
# GNOME may assign the app scope after GTK has already connected to the portal.
install -Dm755 /dev/stdin "$bin" <<'LAUNCH'
#!/bin/sh
exec systemd-run --user --scope --quiet --unit="app-ahko-$$" "$HOME/.local/libexec/ahko" "$@"
LAUNCH
install -Dm644 assets/icon.png "$data/icons/hicolor/512x512/apps/ahko.png"
mkdir -p "$(dirname "$entry")"
cat >"$entry" <<DESKTOP
[Desktop Entry]
Type=Application
Name=ahko
Exec="$bin"
Icon=ahko
Categories=Utility;
Terminal=false
DESKTOP
echo "Launch ahko from the applications menu."
