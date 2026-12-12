'use strict';
const fs = require('fs');

const wasm = fs.readFileSync(process.argv[2]);
const cases = JSON.parse(fs.readFileSync(process.argv[3], 'utf8'));
eval(fs.readFileSync(process.argv[4], 'utf8'));

const go = new Go();

WebAssembly.instantiate(wasm, go.importObject).then((result) => {
  go.run(result.instance);
  setImmediate(() => {
    for (const c of cases) {
      const got = globalThis.omegaClassify(c.cmd);
      if (!got || got.risk !== c.want || Boolean(got.always) !== c.always) {
        console.error(JSON.stringify({ cmd: c.cmd, got, want: c }));
        process.exit(1);
      }
    }
    process.exit(0);
  });
}).catch((e) => {
  console.error(e);
  process.exit(1);
});