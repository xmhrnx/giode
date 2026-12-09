; Giode's elements. The first pattern that matches wins in Helix, so these
; come before Go's, which follow.

(tag_name qualifier: (identifier) @namespace)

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
        key: (literal_element (identifier) @variable.other.member))))
  (#eq? @_style "style"))

; inherits: go
