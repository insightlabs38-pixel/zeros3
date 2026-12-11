"use strict";
const fs=require("node:fs");
const {run}=require("./model.js");
const scope=process.argv[2]||"raw/trace";
const receipt=fs.readFileSync(process.argv[3]||"raw/focused.log","utf8");
let current;
const original={};
for(const l of receipt.split("\n")){
  const start=l.match(/LR464F family=(\w+) files=\d+ updates=\d+ chunks=(\d+) record=(\d+)/);
  if(start){current=start[1];original[current]={count:Number(start[2]),record:Number(start[3]),stages:{}};}
  const v=l.match(/LR464 order=arrival stage=(\d+) packs=(\d+) ingest=(\d+) dead=(\d+)/);
  if(v){if(!current)throw Error("native receipt order");original[current].stages[v[1]]={pack:Number(v[2]),raw:Number(v[3]),dead:Number(v[4])};}
}
for(const family of ["curl","nginx","jq"]){
  const lines=fs.readFileSync(scope+"/"+family+".tsv","utf8").trim().split("\n");
  const rows=lines.map(l=>{
    const [id,bytes,birth,dead]=l.split("\t");
    if(!/^[0-9a-f]{64}$/.test(id))throw Error("bad digest");
    return {id,bytes:Number(bytes),birth:Number(birth),dead:Number(dead),pinNow:[birth==="0",birth==="0",birth==="0",false]};
  });
  const x=original[family];
  if(!x||x.count!==rows.length||new Set(rows.map(r=>r.id)).size!==rows.length)throw Error("record cardinality");
  for(const [step,v] of Object.entries(x.stages)){
    const projected=rows.reduce((n,r)=>n+(r.dead<=Number(step)?r.bytes:0),0);
    if(projected!==v.dead)throw Error("native stage dead bytes do not match");
  }
  for(const target of [512*1024,1024*1024]){
    for(const maxPacks of [4,8]){
      for(const [schedule,cutoffs] of [["one-pass",[1,2,3]],["two-passes",[1,1,2,2,3,3]]])for(const policy of ["stock","tenure","moved","pin","oracle"]){
        const result=run(rows,{cutoffs,target,maxPacks,policy,record:x.record});
        if(target===512*1024 && (result.logical!==x.stages[0].raw||result.initialPacks!==x.stages[0].pack))throw Error("native initial pack geometry does not match");
        process.stdout.write(JSON.stringify({family,target,maxPacks,schedule,...result})+"\n");
      }
    }
  }
}
