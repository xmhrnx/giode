; Giode's .gox additions. Where patterns overlap, the first one wins, as in
; the tree-sitter CLI and Helix, so these come before Go's.

(tag_name qualifier: (identifier) @module)

(tag_name qualifier: (identifier) name: (identifier) @type)

(tag_name
  !qualifier
  name: (identifier) @type
  (#not-match? @type "(?i)^(box|row|stack|grid|text|icon|divider|image|canvas|visible|button)$"))

(tag_name name: (identifier) @tag)

(start_tag ["<" ">"] @punctuation.bracket)
(end_tag ["</" ">"] @punctuation.bracket)
(self_closing_tag ["<" "/>"] @punctuation.bracket)

(attribute name: (identifier) @attribute)
(attribute "=" @operator)
(attribute_value ["{" "}"] @punctuation.special)
(child_expression ["{" "}"] @punctuation.special)
(spread_child ["{" "}"] @punctuation.special)

; style={{Name: value}}: the field names.
(attribute
  name: (identifier) @_style
  value: (attribute_value
    (literal_value
      (keyed_element
        key: (literal_element (identifier) @property))))
  (#eq? @_style "style"))

; Go, from tree-sitter-go.

; Function calls

(call_expression
  function: (identifier) @function)

(call_expression
  function: (identifier) @function.builtin
  (#match? @function.builtin "^(append|cap|close|complex|copy|delete|imag|len|make|new|panic|print|println|real|recover)$"))

(call_expression
  function: (selector_expression
    field: (field_identifier) @function.method))

; Function definitions

(function_declaration
  name: (identifier) @function)

(method_declaration
  name: (field_identifier) @function.method)

; Identifiers

(type_identifier) @type
(field_identifier) @property
(identifier) @variable

; Operators

[
  "--"
  "-"
  "-="
  ":="
  "!"
  "!="
  "..."
  "*"
  "*"
  "*="
  "/"
  "/="
  "&"
  "&&"
  "&="
  "%"
  "%="
  "^"
  "^="
  "+"
  "++"
  "+="
  "<-"
  "<"
  "<<"
  "<<="
  "<="
  "="
  "=="
  ">"
  ">="
  ">>"
  ">>="
  "|"
  "|="
  "||"
  "~"
] @operator

; Keywords

[
  "break"
  "case"
  "chan"
  "const"
  "continue"
  "default"
  "defer"
  "else"
  "fallthrough"
  "for"
  "func"
  "go"
  "goto"
  "if"
  "import"
  "interface"
  "map"
  "package"
  "range"
  "return"
  "select"
  "struct"
  "switch"
  "type"
  "var"
] @keyword

; Literals

[
  (interpreted_string_literal)
  (raw_string_literal)
  (rune_literal)
] @string

(escape_sequence) @escape

[
  (int_literal)
  (float_literal)
  (imaginary_literal)
] @number

[
  (true)
  (false)
  (nil)
  (iota)
] @constant.builtin

(comment) @comment
