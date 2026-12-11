"use strict";
const assert=require("node:assert/strict");
const {run}=require("./model.js");
const reclaimed=run([{id:"a",bytes:8192,birth:0,dead:1},{id:"b",bytes:960,birth:1,dead:4}],
  {cutoffs:[1,2,3],target:16000});
assert.deepEqual(reclaimed.phases.map(p=>[p.live,p.written,p.physical]),[[1,4096,4096],[1,0,4096],[1,0,4096]]);
const actual=Array.from({length:96},(_,i)=>({id:String(i).padStart(3,"0"),bytes:i%6*301+1024,
  birth:i%3,dead:i%4===0?4:i%4===1?3:1,pinNow:[false,i%2===0]}));
const changed=actual.map(x=>({...x,dead:x.dead>2?x.dead+4+(Number(x.id)%5):x.dead}));
for(const p of ["stock","tenure","moved","pin"]){
  const a=run(actual,{cutoffs:[1,2],policy:p,target:16000});
  const b=run(changed,{cutoffs:[1,2],policy:p,target:16000});
  assert.deepEqual(a,b,"future labels affected online "+p);
}
console.log("checked native geometry toy and online no-lookahead invariant");
