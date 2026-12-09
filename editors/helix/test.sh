#!/bin/sh
# Installs the gox language into a temporary Helix configuration, fetches
# and builds the grammar at the commit languages.toml names, and checks
# hx --health gox. Uses hx from PATH, or downloads HELIX_VERSION (Linux x64).
# Needs git and a C compiler; giode on PATH for the language server check.
set -eu

here=$(cd "$(dirname "$0")" && pwd)
tmp=$(mktemp -d)
trap 'rm -rf "$tmp"' EXIT

hx=$(command -v hx || true)
if [ -z "$hx" ]; then
	v=${HELIX_VERSION:-25.07.1}
	curl -fsSL "https://github.com/helix-editor/helix/releases/download/$v/helix-$v-x86_64-linux.tar.xz" | tar xJ -C "$tmp"
	hx="$tmp/helix-$v-x86_64-linux/hx"
	HELIX_RUNTIME="$tmp/helix-$v-x86_64-linux/runtime"
	export HELIX_RUNTIME
fi

export XDG_CONFIG_HOME="$tmp/config"
mkdir -p "$XDG_CONFIG_HOME/helix/runtime/queries"
{ echo 'use-grammars = { only = ["gox"] }'; cat "$here/languages.toml"; } > "$XDG_CONFIG_HOME/helix/languages.toml"
cp -r "$here/runtime/queries/gox" "$XDG_CONFIG_HOME/helix/runtime/queries/"

"$hx" --grammar fetch
"$hx" --grammar build
"$hx" --health gox | tee "$tmp/health"
# Every check but a missing language server binary passes.
if grep -v "giode" "$tmp/health" | grep -q "✘"; then
	echo "FAIL: hx --health gox" >&2
	exit 1
fi
