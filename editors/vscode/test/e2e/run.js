// Runs the extension in VS Code against a small project, with the giode
// CLI named by GIODE_BIN (or on PATH) and gopls on PATH.
// Run: npm run test:e2e (on Linux, under xvfb-run).
const fs = require('fs');
const os = require('os');
const path = require('path');
const { runTests } = require('@vscode/test-electron');

const view = `package app

import "github.com/xmhrnx/giode/v2"

type counter struct{ count int }

func (c counter) view() giode.Element {
	return <stack style={{Gap: 8, Align: ""}}>
		<text>Count {c.count}</text>
	</stack>
}
`;

const files = {
  'go.mod': 'module app\n\ngo 1.22\n\nrequire github.com/xmhrnx/giode/v2 v2.0.0\n\nreplace github.com/xmhrnx/giode/v2 => ./giode\n',
  'giode/go.mod': 'module github.com/xmhrnx/giode/v2\n\ngo 1.22\n',
  'giode/giode.go': `package giode

type Element interface{}

type Styles struct {
	Gap   int
	Align string
}

func Box(st Styles, children ...Element) Element   { return nil }
func Stack(st Styles, children ...Element) Element { return nil }
func Text(s string, st ...Styles) Element          { return nil }
`,
  'view.gox': view,
};

(async () => {
  const dir = fs.mkdtempSync(path.join(os.tmpdir(), 'giode-vscode-'));
  try {
    for (const [name, body] of Object.entries(files)) {
      fs.mkdirSync(path.dirname(path.join(dir, name)), { recursive: true });
      fs.writeFileSync(path.join(dir, name), body);
    }
    const settings = { 'giode.trace.server': 'off' };
    if (process.env.GIODE_BIN) settings['giode.path'] = process.env.GIODE_BIN;
    fs.mkdirSync(path.join(dir, '.vscode'));
    fs.writeFileSync(path.join(dir, '.vscode/settings.json'), JSON.stringify(settings));
    await runTests({
      version: process.env.VSCODE_VERSION || 'stable',
      extensionDevelopmentPath: path.join(__dirname, '../..'),
      extensionTestsPath: path.join(__dirname, 'suite.js'),
      launchArgs: [dir, '--disable-extensions', '--disable-workspace-trust', '--skip-welcome'],
    });
  } catch (err) {
    console.error(err);
    process.exitCode = 1;
  } finally {
    fs.rmSync(dir, { recursive: true, force: true });
  }
})();
