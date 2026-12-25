// Test-only file-read telemetry for official locally supplied TypeScript package.
const fs = require('node:fs');
const path = require('node:path');
const {fileURLToPath} = require('node:url');
const root = path.resolve(process.env.TS622_PACKAGE);
const trace = process.env.TS622_TRACE;
const read = fs.readFileSync;
const events = [];
fs.readFileSync = function(p, ...args) {
  const result = read.call(this,p,...args);
  if (typeof p === 'string' || Buffer.isBuffer(p) || p instanceof URL) {
    const file = path.resolve(p instanceof URL ? fileURLToPath(p) : p.toString());
    if (file.startsWith(root + path.sep)) {
      events.push({file:path.relative(root,file).split(path.sep).join('/'),
        bytes:Buffer.isBuffer(result)?result.length:Buffer.byteLength(result)});
    }
  }
  return result;
};
process.on('exit', () => fs.writeFileSync(trace,JSON.stringify(events)+'\n'));
