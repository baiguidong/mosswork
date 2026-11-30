#!/usr/bin/env bash
set -euo pipefail

repo_dir="$(cd -- "$(dirname -- "${BASH_SOURCE[0]}")" && pwd)"
local_url="http://127.0.0.1:${MOSSWORK_PORT:-8088}"

if ! command -v wails3 >/dev/null 2>&1 && command -v go >/dev/null 2>&1; then
    go_bin="$(go env GOBIN)"
    if [[ -z "$go_bin" ]]; then
        go_path="$(go env GOPATH)"
        go_bin="${go_path%%:*}/bin"
    fi
    export PATH="$PATH:$go_bin"
fi

if ! command -v wails3 >/dev/null 2>&1; then
    echo '未找到 wails3。安装命令：go install github.com/wailsapp/wails/v3/cmd/wails3@v3.0.0-beta.13' >&2
    exit 1
fi

if [[ -z "${WAILS_VITE_PORT:-}" ]]; then
    WAILS_VITE_PORT="$(python3 - <<'PY'
import socket

with socket.socket() as listener:
    listener.bind(("127.0.0.1", 0))
    print(listener.getsockname()[1])
PY
)"
fi
export WAILS_VITE_PORT

if [[ -z "${MOSSWORK_HOME:-}" ]]; then
    MOSSWORK_HOME="$(mktemp -d "${TMPDIR:-/tmp}/mosswork-client-dev.XXXXXX")"
fi
export MOSSWORK_HOME
export MOSSWORK_COMPANY_URL="${MOSSWORK_COMPANY_URL:-$local_url}"
export MOSSWORK_DESKTOP_URL="${MOSSWORK_DESKTOP_URL:-$local_url}"

# Keep relative paths relative to the directory that launched the script.
[[ "$MOSSWORK_HOME" == /* ]] || MOSSWORK_HOME="$PWD/$MOSSWORK_HOME"
if [[ -z "${MOSSWORK_DESKTOP_PORTABLE_ZIP:-}" ]]; then
    runtime_target="$(go env GOHOSTOS)-$(go env GOHOSTARCH)"
    archive_name="mosswork-$runtime_target.zip"
    for archive in "$repo_dir/build-company/payloads/$archive_name" \
        "$repo_dir/desktop/src/bin/local-runtime/$archive_name"; do
        if [[ -f "$archive" && -r "$archive" ]]; then
            MOSSWORK_DESKTOP_PORTABLE_ZIP="$archive"
            break
        fi
    done
fi
if [[ -n "${MOSSWORK_DESKTOP_PORTABLE_ZIP:-}" ]]; then
    if [[ "$MOSSWORK_DESKTOP_PORTABLE_ZIP" != /* ]]; then
        MOSSWORK_DESKTOP_PORTABLE_ZIP="$PWD/$MOSSWORK_DESKTOP_PORTABLE_ZIP"
    fi
    export MOSSWORK_DESKTOP_PORTABLE_ZIP
fi

cd "$repo_dir/desktop/src"
exec wails3 dev "$@"
