// Runs inside VS Code's extension host; see run.js.
const assert = require('assert');
const vscode = require('vscode');

// poll calls fn until it returns something truthy, or fails after a while.
async function poll(what, fn, ms = 90000) {
  const end = Date.now() + ms;
  let last;
  while (Date.now() < end) {
    try {
      last = await fn();
      if (last) return last;
    } catch (err) {
      last = err;
    }
    await new Promise((r) => setTimeout(r, 500));
  }
  throw new Error(`${what}: gave up; last: ${last && last.message ? last.message : JSON.stringify(last)}`);
}

exports.run = async () => {
  const ws = vscode.workspace.workspaceFolders[0].uri;
  const doc = await vscode.workspace.openTextDocument(vscode.Uri.joinPath(ws, 'view.gox'));
  const editor = await vscode.window.showTextDocument(doc);
  assert.strictEqual(doc.languageId, 'gox');
  const at = (marker, delta) => doc.positionAt(doc.getText().indexOf(marker) + delta);

  // Style values, from the schema.
  await poll('style value completion', async () => {
    const list = await vscode.commands.executeCommand(
      'vscode.executeCompletionItemProvider', doc.uri, at('Align: ""', 'Align: "'.length));
    return list.items.some((i) => (i.label.label || i.label) === 'center');
  });
  console.log('style completion: ok');

  // Go, from gopls.
  await poll('hover from gopls', async () => {
    const hovers = await vscode.commands.executeCommand('vscode.executeHoverProvider', doc.uri, at('c.count}', 3));
    const text = hovers.map((h) => h.contents.map((c) => c.value || String(c)).join('\n')).join('\n');
    if (!text.includes('count int')) throw new Error(`hovers: ${JSON.stringify(text)}`);
    return true;
  });
  console.log('Go hover: ok');

  const defs = await vscode.commands.executeCommand('vscode.executeDefinitionProvider', doc.uri, at('c.count}', 3));
  const def = defs[0];
  const target = def.targetUri || def.uri;
  const range = def.targetSelectionRange || def.targetRange || def.range;
  assert.strictEqual(target.toString(), doc.uri.toString());
  assert.deepStrictEqual(range.start, at('count int', 0));
  console.log('definition: ok');

  // A GOX diagnostic from the Giode language server.
  await editor.edit((e) => {
    const s = doc.getText().indexOf('Gap');
    e.replace(new vscode.Range(doc.positionAt(s), doc.positionAt(s + 3)), 'Gapp');
  });
  await poll('diagnostics', async () =>
    vscode.languages.getDiagnostics(doc.uri).some((d) => d.message.includes('did you mean Gap?')));
  console.log('diagnostics: ok');
};
