// The Giode extension: .gox files' language, grammar, and the language
// server the Giode CLI runs (giode lsp).
const vscode = require('vscode');
const { LanguageClient, State } = require('vscode-languageclient/node');

/** @type {LanguageClient | undefined} */
let client;

function serverOptions() {
  const cfg = vscode.workspace.getConfiguration('giode');
  return {
    command: cfg.get('path') || 'giode',
    args: ['lsp'],
  };
}

function clientOptions() {
  const cfg = vscode.workspace.getConfiguration('giode');
  return {
    documentSelector: [{ scheme: 'file', language: 'gox' }],
    initializationOptions: {
      gopls: cfg.get('gopls') || '',
      generateOnSave: cfg.get('generateOnSave', true),
    },
    // Sends giode.* settings to the server when they change.
    synchronize: { configurationSection: 'giode' },
  };
}

async function start() {
  client = new LanguageClient('giode', 'Giode', serverOptions(), clientOptions());
  try {
    await client.start();
  } catch (err) {
    const { command } = serverOptions();
    const install = 'Install the CLI';
    const choice = await vscode.window.showErrorMessage(
      `Giode: "${command} lsp" didn't start (${err && err.message ? err.message : err}). ` +
        'The language server is the Giode CLI\'s lsp command: install the CLI or run ' +
        '"giode self-update", or set giode.path to where it is.',
      install,
    );
    if (choice === install) {
      vscode.env.openExternal(vscode.Uri.parse('https://giode.dev/docs/cli'));
    }
  }
}

async function stop() {
  if (client && client.state !== State.Stopped) {
    await client.stop();
  }
  client = undefined;
}

/** @param {vscode.ExtensionContext} context */
async function activate(context) {
  context.subscriptions.push(
    vscode.commands.registerCommand('giode.restart', async () => {
      await stop();
      await start();
    }),
    vscode.workspace.onDidChangeConfiguration(async (e) => {
      if (e.affectsConfiguration('giode.path') || e.affectsConfiguration('giode.gopls')) {
        await stop();
        await start();
      }
    }),
  );
  await start();
}

function deactivate() {
  return stop();
}

module.exports = { activate, deactivate };
