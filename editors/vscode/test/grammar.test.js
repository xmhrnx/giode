// Tokenizes a .gox file with the grammar and VS Code's Go grammar, and
// checks the scopes of its elements. Run: npm test.
const fs = require('fs');
const path = require('path');
const assert = require('assert');
const vsctm = require('vscode-textmate');
const oniguruma = require('vscode-oniguruma');

const root = path.join(__dirname, '..');
const wasm = fs.readFileSync(require.resolve('vscode-oniguruma/release/onig.wasm')).buffer;
const onig = oniguruma.loadWASM(wasm).then(() => ({
  createOnigScanner: (patterns) => new oniguruma.OnigScanner(patterns),
  createOnigString: (s) => new oniguruma.OnigString(s),
}));

const grammars = {
  'source.gox': path.join(root, 'syntaxes/gox.tmLanguage.json'),
  'gox.injection': path.join(root, 'syntaxes/gox.injection.json'),
  'source.go': require.resolve('tm-grammars/grammars/go.json'),
};

const registry = new vsctm.Registry({
  onigLib: onig,
  loadGrammar: async (scope) => {
    const file = grammars[scope];
    if (!file) return null;
    return vsctm.parseRawGrammar(fs.readFileSync(file, 'utf8'), file);
  },
  getInjections: (scope) => (scope === 'source.gox' ? ['gox.injection'] : undefined),
});

const src = `package main

import "github.com/xmhrnx/giode/v2"

func view(count int, rows []giode.Element) giode.Element {
	if count < 10 && count > 0 {
		count++
	}
	cards := []giode.Element{<text>One</text>}
	return <stack style={{Gap: 16, Align: "center"}}>
		<text style={{FontSize: 48}}>{count}</text>
		<text>Pressed {count} times</text>
		<visible if={count >= 10}>
			<divider/>
		</visible>
		<ui.Card props={"Totals", count}>{...rows}</ui.Card>
		{pick(count > 1, <text>Yes</text>, <text>No</text>)}
	</stack>
}
`;

(async () => {
  const grammar = await registry.loadGrammar('source.gox');
  let stack = vsctm.INITIAL;
  const tokens = [];
  src.split('\n').forEach((line, ln) => {
    const r = grammar.tokenizeLine(line, stack);
    for (const t of r.tokens) {
      tokens.push({ line: ln, text: line.slice(t.startIndex, t.endIndex), scopes: t.scopes });
    }
    stack = r.ruleStack;
  });
  const scopesOf = (line, text) => {
    const t = tokens.find((t) => t.line === line && t.text.trim() === text);
    assert(t, `no token ${JSON.stringify(text)} on line ${line + 1}`);
    return t.scopes.join(' ');
  };
  const expect = (line, text, scope) => {
    const s = scopesOf(line, text);
    assert(s.includes(scope), `line ${line + 1}, ${JSON.stringify(text)}: ${s} lacks ${scope}`);
  };
  const expectNot = (line, text, scope) => {
    const s = scopesOf(line, text);
    assert(!s.includes(scope), `line ${line + 1}, ${JSON.stringify(text)}: ${s} has ${scope}`);
  };

  expect(5, '<', 'keyword.operator');            // count < 10 compares
  expectNot(5, '<', 'meta.tag.gox');
  expect(8, 'text', 'entity.name.tag.gox');       // inside a composite literal (injection)
  expect(9, 'stack', 'entity.name.tag.gox');
  expect(9, 'style', 'entity.other.attribute-name.gox');
  expect(9, 'Gap', 'support.type.property-name.gox');
  expect(9, '"', 'string');
  expect(10, 'FontSize', 'support.type.property-name.gox');
  expect(10, 'count', 'meta.embedded.expression.gox');
  expect(11, 'Pressed', 'meta.tag.children.gox');
  expectNot(11, 'Pressed', 'entity.name.tag');
  expect(12, 'visible', 'entity.name.tag.gox');
  expect(12, 'if', 'entity.other.attribute-name.gox');
  expect(13, 'divider', 'entity.name.tag.gox');
  expect(15, 'ui', 'entity.name.namespace.gox');
  expect(15, 'Card', 'support.class.component.gox');
  expect(15, 'props', 'entity.other.attribute-name.gox');
  expect(16, 'Yes', 'meta.tag.children.gox');      // an element inside {expr}
  expect(17, 'stack', 'entity.name.tag.gox');      // the closing tag
  expect(18, '}', 'punctuation');
  expectNot(18, '}', 'meta.tag.gox');               // the element closed
  console.log('grammar: ok');
})().catch((e) => {
  console.error(e.message);
  process.exit(1);
});
