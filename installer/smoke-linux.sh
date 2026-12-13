#!/usr/bin/env bash
set -euo pipefail

if [[ $# -ne 2 ]]; then
    printf 'Usage: bash %s <linux-amd64-installer.zip> <built-fabric.jar>\n' "$0" >&2
    exit 2
fi

archive=$1
jar=$2
expected_version=$(unzip -p "$jar" fabric.mod.json | python3 -c '
import json
import sys

print(json.load(sys.stdin)["version"])
')
expected_digest=$(sha256sum < "$jar")
expected_digest=${expected_digest%% *}

smoke_dir=$(mktemp -d)
trap 'rm -rf -- "$smoke_dir"' EXIT
unzip -q "$archive" -d "$smoke_dir/package"
installer=$smoke_dir/package/NexoraInstaller
if [[ ! -x "$installer" ]]; then
    printf 'The extracted installer is missing or lacks execute permission.\n' >&2
    exit 1
fi
actual_version=$("$installer" --version)
if [[ "$actual_version" != "$expected_version" ]]; then
    printf 'Expected installer version %s, got %s.\n' "$expected_version" "$actual_version" >&2
    exit 1
fi

game_dir="$smoke_dir/Selected profile"
other_game_dir="$smoke_dir/Other profile"
mkdir -p "$game_dir/saves/test-world" "$other_game_dir"
printf 'test world\n' > "$game_dir/saves/test-world/marker"

verify_installation() {
    cmp "$jar" "$game_dir/mods/nexora-foundation.jar"
    printf '%s\n' "$expected_digest" | cmp - "$game_dir/mods/.nexora-installed"
}

"$installer" --game-dir "$game_dir"
verify_installation
repeat_output=$("$installer" --game-dir "$game_dir")
printf '%s\n' "$repeat_output"
if [[ "$repeat_output" != "Nexora $expected_version is already installed in "* ]]; then
    printf 'Repeated installation did not report the installed version.\n' >&2
    exit 1
fi
verify_installation

printf 'test world\n' | cmp - "$game_dir/saves/test-world/marker"
if [[ ! -d "$other_game_dir" || -n "$(ls -A -- "$other_game_dir")" ]]; then
    printf 'The installer modified the unselected profile.\n' >&2
    exit 1
fi
