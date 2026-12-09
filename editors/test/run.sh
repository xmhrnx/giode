#!/bin/sh
# Runs an editor's test against a small Giode project in a temporary folder:
#
#   editors/test/run.sh nvim     Neovim 0.9 or later
#   editors/test/run.sh emacs    Emacs 29 or later, built with tree-sitter
#
# Needs giode (the CLI, for giode lsp) and gopls on PATH or in GOPATH/bin, a
# C compiler for the gox parser and, for Neovim, git to fetch Go's queries.
set -eu

editors=$(cd "$(dirname "$0")/.." && pwd)
tmp=$(mktemp -d)
trap 'rm -rf "$tmp"' EXIT

# The project: view.gox over a stand-in for Giode with what it uses.
mkdir -p "$tmp/proj/giode"
cat > "$tmp/proj/go.mod" <<'EOF'
module app

go 1.22

require github.com/xmhrnx/giode/v2 v2.0.0

replace github.com/xmhrnx/giode/v2 => ./giode
EOF
cat > "$tmp/proj/giode/go.mod" <<'EOF'
module github.com/xmhrnx/giode/v2

go 1.22
EOF
cat > "$tmp/proj/giode/giode.go" <<'EOF'
package giode

type Element interface{}

type Styles struct {
	Gap   int
	Align string
}

func Box(st Styles, children ...Element) Element   { return nil }
func Stack(st Styles, children ...Element) Element { return nil }
func Text(s string, st ...Styles) Element          { return nil }
EOF
cat > "$tmp/proj/view.gox" <<'EOF'
package app

import "github.com/xmhrnx/giode/v2"

type counter struct{ count int }

func (c counter) view() giode.Element {
	return <stack style={{Gap: 8, Align: "center"}}>
		<text>Count {c.count}</text>
	</stack>
}
EOF
git -C "$tmp/proj" init -q 2>/dev/null || true

PATH="$PATH:$(go env GOPATH 2>/dev/null || echo "$HOME/go")/bin"
export PATH

parser() {
	cc -shared -fPIC -O2 -I"$editors/tree-sitter-gox/src" \
		"$editors/tree-sitter-gox/src/parser.c" -o "$1"
}

case "${1:-}" in
nvim)
	# The parser, and Go's highlight queries (which gox's inherit) from the
	# tree-sitter-go the grammar extends.
	mkdir -p "$tmp/rtp/parser" "$tmp/rtp/queries"
	parser "$tmp/rtp/parser/gox.so"
	git -c advice.detachedHead=false clone -q --depth 1 --filter=blob:none --sparse --branch v0.25.0 \
		https://github.com/tree-sitter/tree-sitter-go "$tmp/tree-sitter-go"
	git -C "$tmp/tree-sitter-go" sparse-checkout set queries
	cp -r "$tmp/tree-sitter-go/queries" "$tmp/rtp/queries/go"
	cd "$tmp/proj"
	nvim --headless --clean \
		--cmd "set rtp^=$editors/nvim,$tmp/rtp" \
		-c "luafile $editors/nvim/test/test.lua" view.gox
	;;
emacs)
	mkdir -p "$tmp/ts"
	parser "$tmp/ts/libtree-sitter-gox.so"
	cd "$editors/emacs/test"
	GOX_TS_DIR="$tmp/ts" emacs --batch -Q -L .. -l test.el "$tmp/proj"
	;;
*)
	echo "usage: $0 nvim|emacs" >&2
	exit 2
	;;
esac
