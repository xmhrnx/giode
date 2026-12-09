#!/bin/sh
# Runs syntax_test_gox.gox with Sublime Text's syntax test runner (Linux,
# x64), over the Go syntax of the same Sublime build. ST_BUILD picks it.
set -eu

here=$(cd "$(dirname "$0")" && pwd)
build=${ST_BUILD:-4200}
tmp=$(mktemp -d)
trap 'rm -rf "$tmp"' EXIT

curl -fsSL "https://download.sublimetext.com/st_syntax_tests_build_${build}_x64.tar.xz" | tar xJ -C "$tmp"
st="$tmp/st_syntax_tests"

# Sublime's own packages at that build: Go, which gox extends, and those Go embeds.
git -c advice.detachedHead=false clone -q --depth 1 --filter=blob:none --sparse \
	--branch "v$build" https://github.com/sublimehq/Packages "$tmp/packages"
git -C "$tmp/packages" sparse-checkout set Go CSS Diff HTML JavaScript JSON Markdown "Regular Expressions" ShellScript SQL XML YAML
for p in Go CSS Diff HTML JavaScript JSON Markdown "Regular Expressions" ShellScript SQL XML YAML; do
	cp -r "$tmp/packages/$p" "$st/Data/Packages/"
	# Only gox's tests run.
	find "$st/Data/Packages/$p" -name 'syntax_test_*' -delete
done
mkdir -p "$st/Data/Packages/Gox"
cp "$here"/*.sublime-syntax "$here"/*.tmPreferences "$here"/syntax_test_gox.gox "$st/Data/Packages/Gox/"

cd "$st"
./syntax_tests
