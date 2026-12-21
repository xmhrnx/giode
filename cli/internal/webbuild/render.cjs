// Use the same js/wasm binary at build time and in the browser.
const fs = require("node:fs");
if (!globalThis.crypto) globalThis.crypto = require("node:crypto").webcrypto;
require(process.argv[2]);
const go = new Go();
go.exit = code => { process.exitCode = code; };
globalThis.giodePublish = json => fs.writeFileSync(process.argv[4], json, {flag:"wx"});
WebAssembly.instantiate(fs.readFileSync(process.argv[3]), go.importObject)
  .then(({instance}) => go.run(instance))
  .catch(error => { console.error(error); process.exitCode = 1; });
