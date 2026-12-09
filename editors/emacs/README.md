# Giode for Emacs

`gox-mode`, for [Giode](https://giode.dev)'s `.gox` view files in Emacs 29 or later:
highlighting and indentation with the gox tree-sitter grammar (or, without it, highlighting by
regular expressions), and the Giode CLI's language server (`giode lsp`) through Eglot for style
completion and checking and, through gopls, Go completion, hover, definitions and errors.

The language server needs the [Giode CLI](https://giode.dev/docs/cli) on `PATH` and
[gopls](https://go.dev/gopls).

## Installing

```elisp
(package-vc-install '(gox-mode :url "https://github.com/xmhrnx/giode" :lisp-dir "editors/emacs"))
```

or, from a clone of Giode's repository:

```elisp
(add-to-list 'load-path "~/src/giode/editors/emacs")
(require 'gox-mode)
```

Then `M-x gox-install-grammar` builds the tree-sitter grammar (it needs a C compiler), and
Eglot starts the server with `M-x eglot`, or in every `.gox` file with:

```elisp
(add-hook 'gox-mode-hook #'eglot-ensure)
```

## Settings

`M-x customize-group RET gox`: `gox-giode-program` (the Giode CLI), `gox-gopls` (the gopls to
use, or `"off"`), `gox-generate-on-save` and `gox-indent-offset`.

## Testing

`../test/run.sh emacs` opens a small project and checks highlighting, indentation and hover.
