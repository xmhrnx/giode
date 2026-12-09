; Where patterns overlap, the last one wins in Zed, so the general ones
; come first.

(identifier) @variable
(type_identifier) @type
(field_identifier) @property
(package_identifier) @namespace

(parameter_declaration (identifier) @variable.parameter)
(variadic_parameter_declaration (identifier) @variable.parameter)

(label_name) @label

(const_spec name: (identifier) @constant)

; Functions

(call_expression
  function: (identifier) @function)

(call_expression
  function: (selector_expression
    field: (field_identifier) @function.method))

(call_expression
  function: (identifier) @function.builtin
  (#match? @function.builtin "^(append|cap|clear|close|complex|copy|delete|imag|len|make|max|min|new|panic|print|println|real|recover)$"))

(function_declaration
  name: (identifier) @function)

(method_declaration
  name: (field_identifier) @function.method)

(method_elem
  name: (field_identifier) @function.method)

; Operators and punctuation

[
  "--" "-" "-=" ":=" "!" "!=" "..." "*" "*=" "/" "/=" "&" "&&" "&=" "&^" "&^="
  "%" "%=" "^" "^=" "+" "++" "+=" "<-" "<" "<<" "<<=" "<=" "=" "==" ">" ">="
  ">>" ">>=" "|" "|=" "||" "~"
] @operator

["(" ")" "[" "]" "{" "}"] @punctuation.bracket
["," "." ":" ";"] @punctuation.delimiter

; Keywords

[
  "break" "case" "chan" "const" "continue" "default" "defer" "else" "fallthrough"
  "for" "func" "go" "goto" "if" "import" "interface" "map" "package" "range"
  "return" "select" "struct" "switch" "type" "var"
] @keyword

; Literals

[
  (interpreted_string_literal)
  (raw_string_literal)
  (rune_literal)
] @string

(escape_sequence) @string.escape

[
  (int_literal)
  (float_literal)
  (imaginary_literal)
] @number

[(true) (false)] @boolean
[(nil) (iota)] @constant.builtin

(comment) @comment

; Giode's elements

(tag_name name: (identifier) @tag)

(tag_name
  !qualifier
  name: (identifier) @type
  (#not-match? @type "(?i)^(box|row|stack|grid|text|icon|divider|image|canvas|visible|button)$"))

(tag_name qualifier: (identifier) name: (identifier) @type)

(tag_name qualifier: (identifier) @namespace)

(start_tag ["<" ">"] @punctuation.bracket)
(end_tag ["</" ">"] @punctuation.bracket)
(self_closing_tag ["<" "/>"] @punctuation.bracket)

(attribute name: (identifier) @attribute)
(attribute "=" @operator)
(attribute_value ["{" "}"] @punctuation.special)
(child_expression ["{" "}"] @punctuation.special)
(spread_child ["{" "}"] @punctuation.special)

(text) @text.literal

; style={{Name: value}}: the field names.
(attribute
  name: (identifier) @_style
  value: (attribute_value
    (literal_value
      (keyed_element
        key: (literal_element (identifier) @property))))
  (#eq? @_style "style"))
