/**
 * @file Giode's .gox files: Go whose expressions can also be elements,
 * written like JSX.
 * @license MIT
 */

/// <reference types="tree-sitter-cli/dsl" />
// @ts-check

const go = require('tree-sitter-go/grammar');

module.exports = grammar(go, {
  name: 'gox',

  rules: {
    _expression: ($, original) => choice(original, $.element),

    // <stack style={{Gap: 8}}>...</stack>, or <divider/>.
    element: $ => choice(
      seq($.start_tag, repeat($._child), $.end_tag),
      $.self_closing_tag,
    ),

    start_tag: $ => seq('<', field('name', $.tag_name), repeat($.attribute), '>'),
    end_tag: $ => seq('</', field('name', $.tag_name), '>'),
    self_closing_tag: $ => seq('<', field('name', $.tag_name), repeat($.attribute), '/>'),

    // Box, ui.Card, giode.Input.Text.
    tag_name: $ => seq(repeat(seq(field('qualifier', $.identifier), '.')), field('name', $.identifier)),

    // disabled, title="Read me", clear={}, lines={2, 4}, style={{...}}.
    attribute: $ => seq(
      field('name', $.identifier),
      optional(seq('=', field('value', $.attribute_value))),
    ),
    attribute_value: $ => choice(
      $.interpreted_string_literal,
      seq('{', optional(choice($.literal_value, seq($._expression, repeat(seq(',', $._expression))))), '}'),
    ),

    _child: $ => choice($.element, $.text, $.child_expression, $.spread_child),

    // Text between tags; whitespace around it isn't part of it.
    text: _ => token(prec(-1, /[^{}<>\s]([^{}<>\n]*[^{}<>\s])?/)),

    // {expr}, or {/* a comment */}.
    child_expression: $ => seq('{', optional($._expression), '}'),

    // {...slice}
    spread_child: $ => seq('{', '...', $._expression, '}'),
  },
});
