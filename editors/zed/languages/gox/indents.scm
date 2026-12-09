[
  (assignment_statement)
  (call_expression)
  (selector_expression)
] @indent

(_ "[" "]" @end) @indent
(_ "{" "}" @end) @indent
(_ "(" ")" @end) @indent

(element (start_tag) (end_tag) @end) @indent
