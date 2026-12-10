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
  'source.go': require.resolve('tm-grammars/grammars/go.json'),
};

const registry = new vsctm.Registry({
  onigLib: onig,
  loadGrammar: async (scope) => {
    const file = grammars[scope];
    if (!file) return null;
    return vsctm.parseRawGrammar(fs.readFileSync(file, 'utf8'), file);
  },
});

const src = `package main

import "github.com/xmhrnx/giode/v2"

func view(count int, rows []giode.Element) giode.Element {
	if count < 10 && count > 0 {
		count++
	}
	cards := []giode.Element{<text>One</text>}
	return <StAcK style={{Gap: 16, Align: "center"}}>
		<text style={{FontSize: 48}}>{count}</text>
		<text>Pressed {count} times</text>
		<visible if={count >= 10}>
			<divider/>
		</visible>
		<ui.Card props={"Totals", count}>{...rows}</ui.Card>
		{pick(count > 1, <text>Yes</text>, <text>No</text>)}
	</stack>
}

func controls(save func()) {
	field := <giode.Input.Text props={"Email"}/>
	_ = wrap(<BuTtOn onClick={func() { save() }}>Save</button>)
	_ = <v.Pane props={wrap(<giode.Input.Text props={"Name"}/>), field}/>
	_ = <Text>{ok && count <limit && ready}</Text>
	_ = <Accordion singleOpen><item title="Account"><text>Details</text></item></Accordion>
	_ = <giode.Input.Text placeholder="Email" required lines={2, 4}/>
	_ = <DocTabs noTabMenu={} />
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
  expect(9, 'StAcK', 'entity.name.tag.gox');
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
  expect(21, 'giode', 'entity.name.namespace.gox');
  expect(21, 'Input', 'entity.name.namespace.gox');
  expect(21, 'Text', 'support.class.component.gox');
  expect(22, 'BuTtOn', 'entity.name.tag.gox');
  expect(22, 'onClick', 'entity.other.attribute-name.gox');
  expect(22, 'func', 'keyword');
  expect(22, 'button', 'entity.name.tag.gox');
  expect(23, 'Pane', 'support.class.component.gox');
  expect(23, 'Input', 'entity.name.namespace.gox');
  expect(23, 'Text', 'support.class.component.gox');
  expect(24, 'limit', 'meta.embedded.expression.gox');
  expectNot(24, 'limit', 'support.class.component.gox');
  expect(25, 'singleOpen', 'entity.other.attribute-name.gox');
  expect(25, 'title', 'entity.other.attribute-name.gox');
  expect(25, 'Account', 'string');
  expect(26, 'required', 'entity.other.attribute-name.gox');
  expect(26, 'lines', 'entity.other.attribute-name.gox');
  expect(26, '4', 'constant.numeric');
  expect(27, 'noTabMenu', 'entity.other.attribute-name.gox');
  console.log('grammar: ok');
})().catch((e) => {
  console.error(e.message);
  process.exit(1);
});
