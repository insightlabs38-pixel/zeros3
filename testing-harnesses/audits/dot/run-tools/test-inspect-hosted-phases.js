const assert=require("node:assert/strict");
const crypto=require("node:crypto");
const {sha256Text,validatePhase}=require("./inspect-hosted-phases");
const hash=s=>crypto.createHash("sha256").update(s,"utf8").digest("hex");
for(const n of [0,1,55,56,57,63,64,65,119,120,129,19991])
 for(const s of ["x".repeat(n),"🜁😀\n".repeat(n),"\ud800".repeat(n)])
  assert.equal(sha256Text(s),hash(s));
const p="a".repeat(64),log="PASS\n",good=p+" "+hash(log)+"\n";
assert.equal(validatePhase("owner-race",good,log).inputFingerprint,p);
assert.throws(()=>validatePhase("owner-race",good,log+" "));
const empty="testing: warning: no tests to run\n";
assert.throws(()=>validatePhase("owner-race",p+" "+hash(empty)+"\n",empty));
assert.throws(()=>validatePhase("owner-race",good.slice(10),log));
assert.throws(()=>validatePhase("owner-race",good+"\n",log));
console.log("36 Node crypto comparisons and five log/marker controls pass");
