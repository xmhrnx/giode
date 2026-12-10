;;; gox-mode.el --- Giode's .gox view files  -*- lexical-binding: t; -*-

;; URL: https://github.com/xmhrnx/giode/tree/main/editors/emacs
;; Version: 0.1.0
;; Package-Requires: ((emacs "29.1"))
;; Keywords: languages go
;; SPDX-License-Identifier: Apache-2.0

;;; Commentary:

;; A major mode for Giode's .gox files: Go whose expressions can also be
;; elements, written like JSX.
;;
;; - Highlighting and indentation with the gox tree-sitter grammar, once
;;   it's installed: M-x gox-install-grammar.  Without it, elements are
;;   highlighted by regular expressions.
;; - The Giode CLI's language server, giode lsp, with Eglot (M-x eglot):
;;   style completion and checking, and Go completion, hover, definitions
;;   and errors through gopls.
;;
;; Setup:
;;
;;   (require 'gox-mode)
;;   (add-hook 'gox-mode-hook #'eglot-ensure)   ; to start the server

;;; Code:

(require 'treesit)
(require 'eglot)

(defgroup gox nil
  "Giode's .gox files."
  :group 'languages
  :prefix "gox-")

(defcustom gox-giode-program "giode"
  "The Giode CLI, which runs the language server (giode lsp)."
  :type 'string)

(defcustom gox-gopls ""
  "The gopls the language server uses: empty finds it, \"off\" runs none."
  :type 'string)

(defcustom gox-indent-offset 4
  "Indentation of a level, in columns.  .gox files indent with tabs."
  :type 'integer
  :safe #'integerp)

(defface gox-tag-face '((t :inherit font-lock-function-call-face))
  "Built-in Giode element tags.")

(defface gox-component-face '((t :inherit font-lock-type-face))
  "Go component tags.")

(defface gox-attribute-face '((t :inherit font-lock-constant-face))
  "Attributes: style, props and if.")

(defface gox-style-field-face '((t :inherit font-lock-property-name-face))
  "Field names in style={{...}}.")

;;; The grammar

(defconst gox-grammar-source
  '(gox "https://github.com/xmhrnx/giode" "main" "editors/tree-sitter-gox/src")
  "Where the gox tree-sitter grammar comes from.
An entry of `treesit-language-source-alist'.")

(defun gox-install-grammar ()
  "Build and install the gox tree-sitter grammar from Giode's repository."
  (interactive)
  (add-to-list 'treesit-language-source-alist gox-grammar-source)
  (treesit-install-language-grammar 'gox))

(defconst gox--keywords
  '("break" "case" "chan" "const" "continue" "default" "defer" "else"
    "fallthrough" "for" "func" "go" "goto" "if" "import" "interface" "map"
    "package" "range" "return" "select" "struct" "switch" "type" "var"))

(defun gox--font-lock-settings ()
  "Tree-sitter highlighting of .gox files."
  (treesit-font-lock-rules
   :language 'gox
   :feature 'comment
   '((comment) @font-lock-comment-face)

   :language 'gox
   :feature 'keyword
   `([,@gox--keywords] @font-lock-keyword-face)

   :language 'gox
   :feature 'string
   '([(interpreted_string_literal) (raw_string_literal) (rune_literal)]
     @font-lock-string-face)

   :language 'gox
   :feature 'number
   '([(int_literal) (float_literal) (imaginary_literal)] @font-lock-number-face)

   :language 'gox
   :feature 'constant
   '([(true) (false) (nil) (iota)] @font-lock-constant-face
     (const_spec name: (identifier) @font-lock-constant-face))

   :language 'gox
   :feature 'type
   '((type_identifier) @font-lock-type-face
     (package_identifier) @font-lock-constant-face)

   :language 'gox
   :feature 'definition
   '((function_declaration name: (identifier) @font-lock-function-name-face)
     (method_declaration name: (field_identifier) @font-lock-function-name-face)
     (type_spec name: (type_identifier) @font-lock-type-face))

   :language 'gox
   :feature 'function
   '((call_expression function: (identifier) @font-lock-function-call-face)
     (call_expression
      function: (selector_expression field: (field_identifier) @font-lock-function-call-face)))

   :language 'gox
   :feature 'element
   :override t
   '((tag_name (identifier) @gox--tag-face)
     (attribute name: (identifier) @gox-attribute-face)
     (attribute
      name: (identifier) @_style
      value: (attribute_value
              (literal_value
               (keyed_element
                key: (literal_element (identifier) @gox-style-field-face))))
      (:equal @_style "style")))

   :language 'gox
   :feature 'property
   '((field_identifier) @font-lock-property-use-face)

   :language 'gox
   :feature 'bracket
   '((["(" ")" "[" "]" "{" "}"]) @font-lock-bracket-face
     (start_tag ["<" ">"] @font-lock-bracket-face)
     (end_tag ["</" ">"] @font-lock-bracket-face)
     (self_closing_tag ["<" "/>"] @font-lock-bracket-face))))

(defconst gox--elements '("box" "row" "stack" "grid" "text" "icon" "divider" "image" "canvas" "visible" "button"))

(defun gox--tag-face (node override start end &rest _)
  "Fontify the tag name NODE: a component, a package or an element.
OVERRIDE, START and END are as for `treesit-fontify-with-override'."
  (let* ((text (treesit-node-text node t))
         (next (treesit-node-next-sibling node))
         (previous (treesit-node-prev-sibling node))
         (face (cond ((and next (equal (treesit-node-type next) ".")) 'font-lock-constant-face)
                     ((and previous (equal (treesit-node-type previous) ".")) 'gox-component-face)
                     ((member (downcase text) gox--elements) 'gox-tag-face)
                     (t 'gox-component-face))))
    (treesit-fontify-with-override
     (treesit-node-start node) (treesit-node-end node) face override start end)))

(defun gox--indent-rules ()
  "Tree-sitter indentation of .gox files."
  `((gox
     ((parent-is "source_file") column-0 0)
     ((node-is ")") parent-bol 0)
     ((node-is "]") parent-bol 0)
     ((node-is "}") parent-bol 0)
     ((node-is "end_tag") parent-bol 0)
     ((node-is ">") parent-bol 0)
     ((node-is "/>") parent-bol 0)
     ((node-is "labeled_statement") no-indent 0)
     ((parent-is "statement_list") parent-bol 0)
     ((parent-is "element") parent-bol gox-indent-offset)
     ((parent-is "start_tag") parent-bol gox-indent-offset)
     ((parent-is "self_closing_tag") parent-bol gox-indent-offset)
     ((parent-is "argument_list") parent-bol gox-indent-offset)
     ((parent-is "block") parent-bol gox-indent-offset)
     ((parent-is "communication_case") parent-bol gox-indent-offset)
     ((parent-is "const_declaration") parent-bol gox-indent-offset)
     ((parent-is "default_case") parent-bol gox-indent-offset)
     ((parent-is "expression_case") parent-bol gox-indent-offset)
     ((parent-is "type_case") parent-bol gox-indent-offset)
     ((parent-is "expression_switch_statement") parent-bol 0)
     ((parent-is "type_switch_statement") parent-bol 0)
     ((parent-is "select_statement") parent-bol 0)
     ((parent-is "field_declaration_list") parent-bol gox-indent-offset)
     ((parent-is "import_spec_list") parent-bol gox-indent-offset)
     ((parent-is "interface_type") parent-bol gox-indent-offset)
     ((parent-is "literal_value") parent-bol gox-indent-offset)
     ((parent-is "parameter_list") parent-bol gox-indent-offset)
     ((parent-is "var_declaration") parent-bol gox-indent-offset)
     (no-node parent-bol 0)
     (catch-all parent-bol 0))))

;;; Without the grammar

(defun gox--after-tag-name-p (pos)
  "Return non-nil when POS follows a name in a GOX opening tag."
  (save-match-data
    (save-excursion
      (goto-char pos)
      (let ((depth (car (syntax-ppss))) found)
        (while (and (not found) (re-search-backward "[<>]" nil t))
          (let ((state (syntax-ppss)))
            (unless (or (nth 3 state) (nth 4 state) (> (car state) depth))
              (setq found (if (and (eq (char-after) ?<)
                                   (looking-at "<[[:alpha:]_][[:alnum:]_.]*[[:space:]]")
                                   (= (car state) depth))
                              'tag 'go)))))
        (eq found 'tag)))))

(defconst gox--regexp-font-lock
  `((,(regexp-opt gox--keywords 'symbols) . font-lock-keyword-face)
    ("\\_<func\\s-+\\(?:([^)]*)\\s-*\\)?\\([[:alpha:]_][[:alnum:]_]*\\)" 1 font-lock-function-name-face)
    ("</?\\(\\(?:[[:alpha:]_][[:alnum:]_]*\\.\\)*\\)\\([[:alpha:]_][[:alnum:]_]*\\)\\_>"
     (1 'font-lock-constant-face)
     (2 (if (and (equal (match-string-no-properties 1) "")
                (member (downcase (match-string-no-properties 2)) gox--elements))
            'gox-tag-face 'gox-component-face)))
    ("[[:space:]]+\\([[:alpha:]_][[:alnum:]_]*\\)"
     (1 (when (gox--after-tag-name-p (match-beginning 1)) 'gox-attribute-face)))
    ("\\_<\\([A-Z][[:alnum:]_]*\\):" 1 'gox-style-field-face))
  "Highlighting of .gox files without the tree-sitter grammar.")

;;; The mode

(defvar gox-mode-syntax-table
  (let ((table (make-syntax-table)))
    (modify-syntax-entry ?/ ". 124b" table)
    (modify-syntax-entry ?* ". 23" table)
    (modify-syntax-entry ?\n "> b" table)
    (modify-syntax-entry ?_ "_" table)
    (modify-syntax-entry ?` "\"" table)
    (modify-syntax-entry ?' "\"" table)
    (modify-syntax-entry ?< "." table)
    (modify-syntax-entry ?> "." table)
    table)
  "Syntax table of `gox-mode'.")

;;;###autoload
(define-derived-mode gox-mode prog-mode "Gox"
  "Major mode for Giode's .gox files: Go with JSX-like elements."
  :syntax-table gox-mode-syntax-table
  (setq-local comment-start "// ")
  (setq-local comment-end "")
  (setq-local comment-start-skip "\\(//+\\|/\\*+\\)\\s-*")
  (setq-local indent-tabs-mode t)
  (setq-local tab-width gox-indent-offset)
  (if (treesit-ready-p 'gox t)
      (progn
        (treesit-parser-create 'gox)
        (setq-local treesit-font-lock-settings (gox--font-lock-settings))
        (setq-local treesit-font-lock-feature-list
                    '((comment definition)
                      (keyword string type element)
                      (number constant function property)
                      (bracket)))
        (setq-local treesit-simple-indent-rules (gox--indent-rules))
        (setq-local treesit-defun-type-regexp
                    (regexp-opt '("function_declaration" "method_declaration" "type_declaration")))
        (treesit-major-mode-setup))
    (setq-local font-lock-defaults '(gox--regexp-font-lock))))

;;;###autoload
(add-to-list 'auto-mode-alist '("\\.gox\\'" . gox-mode))

(defun gox--eglot-contact (_interactive)
  "How Eglot starts the language server."
  (list gox-giode-program "lsp"
        :initializationOptions
        (list :gopls gox-gopls)))

;;;###autoload
(with-eval-after-load 'eglot
  (add-to-list 'eglot-server-programs '(gox-mode . gox--eglot-contact)))

(provide 'gox-mode)
;;; gox-mode.el ends here
