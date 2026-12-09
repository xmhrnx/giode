; inherits: go

; Giode's elements. Later patterns win in Neovim, so these follow Go's.

(tag_name name: (identifier) @tag)

(tag_name
  !qualifier
  name: (identifier) @type
  (#not-vim-match? @type "\\c^\\%(box\\|row\\|stack\\|grid\\|text\\|icon\\|divider\\|image\\|canvas\\|visible\\|button\\)$"))

(tag_name qualifier: (identifier) name: (identifier) @type)

(tag_name qualifier: (identifier) @module)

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
