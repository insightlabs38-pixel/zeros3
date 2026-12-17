const assert=require("node:assert/strict");
const crypto=require("node:crypto");
const {sha256Text,validatePhase,inspectHosted}=require("./inspect-hosted-phases");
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

(async()=>{
 const commit="d".repeat(40),owner="b".repeat(40),engine="c".repeat(40),ownerPath="owner-df121122",stage="ma7";
 const data={
   [ownerPath+"/manifest.json"]:JSON.stringify({revision:owner,engine,files:[{path:"zeros3.go",git_blob:engine}]}),
   [stage+"/run.sh"]:`base=${ownerPath}/upstream/zeros3.go; test "x" = ${engine}`,
   [stage+"/run.exit"]:"0\n",
   [stage+"/raw/owner-race.log"]:log,
   [stage+"/raw/owner-race.log.owner-race.sha256"]:good,
 };
 const run=()=>inspectHosted({commit,stage,phases:["owner-race"],owner,engine,ownerPath,fetchText:async(key,at)=>{
   assert.equal(at,commit); if(!(key in data))throw Error("missing "+key); return data[key];
 }});
 assert.equal((await run()).status,"recorded_complete");
 data[stage+"/run.exit"]="1\n";
 await assert.rejects(run,/completion marker/);
 data[stage+"/run.exit"]="0\n";
 data[stage+"/run.sh"]=data[stage+"/run.sh"].replace(ownerPath,"owner-df119120");
 await assert.rejects(run,/launcher owner mismatch/);
 console.log("hosted stage, failed completion and wrong owner controls pass");
})().catch(e=>{console.error(e);process.exitCode=1});
