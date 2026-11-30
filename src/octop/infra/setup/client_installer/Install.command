#!/bin/sh
set -eu
cd "$(dirname "$0")"
test -s payload/mosswork.dmg
if [ ! -s payload/server-url.txt ] || [ -z "$(cat payload/server-url.txt)" ]; then
    exec open ./payload/mosswork.dmg
fi
settings_dir=${MOSSWORK_HOME:-"$HOME/.mosswork"}
umask 077
mkdir -p "$settings_dir"
settings="$settings_dir/desktop-settings.json"
staged=$(mktemp "$settings_dir/.desktop-settings.XXXXXX")
trap 'rm -f "$staged"' EXIT
if [ -f "$settings" ]; then
    cp "$settings" "$staged"
else
    printf '{}\n' > "$staged"
fi
plutil -convert xml1 "$staged"
origin=$(cat payload/server-url.txt)
# Keep other preferences, and never resume an account from a different server.
if [ "$(plutil -extract companyUrl raw "$staged" 2>/dev/null || true)" != "$origin" ]; then
    plutil -replace companyRemember -bool false "$staged"
    plutil -replace companyAccountLogin -bool false "$staged"
fi
plutil -replace companyUrl -string "$origin" "$staged"
plutil -replace connectionMode -string company "$staged"
plutil -convert json "$staged"
mv -f "$staged" "$settings"
open ./payload/mosswork.dmg
