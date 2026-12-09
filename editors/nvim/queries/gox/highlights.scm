; inherits: go

; Giode's elements. Later patterns win in Neovim, so these follow Go's.

(tag_name (identifier) @tag)

(tag_name
  (identifier) @type
  (#lua-match? @type "^[A-Z]"))

(tag_name
  . (identifier) @module
  (identifier))

(start_tag ["<" ">"] @tag.delimiter)
(end_tag ["</" ">"] @tag.delimiter)
(self_closing_tag ["<" "/>"] @tag.delimiter)

(attribute name: (identifier) @tag.attribute)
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
