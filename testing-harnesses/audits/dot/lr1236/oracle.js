"use strict";
const assert=require("node:assert/strict");
function rng(seed){return ()=>{seed=(Math.imul(seed,1664525)+1013904223)>>>0;return seed>>>11;}}
const out={};
for(const mode of ["roomy","count","byte","stage","hot-cobatch","warm-only","target-bound"]){
  const row={n:0,stockZeroWaste:0,allSingletonWrong:0,scopedDrops:0,scopedSourceBytes:0,scopedWrites:0,scopeWrong:0,sameTierNoFileGain:0};
  for(let i=1;i<=4096;i++){
    const r=rng(9012+i), target=mode==="target-bound"?22:64;
    const picked=[];
    const c=mode==="count"?1:(mode==="target-bound"||mode==="hot-cobatch"||mode==="warm-only")?2:8;
    const cb=mode==="byte"?9+r()%12:1000;
    const sb=mode==="stage"?6+r()%16:1000;
    const shapes=Array.from({length:8},(_,j)=>({key:j,t:0,src:4+r()%14,live:4+r()%10,reason:"merge"}));
    if(mode==="hot-cobatch"||mode==="warm-only"||mode==="target-bound"){
      shapes.unshift({key:-1,t:mode==="warm-only"?1:0,src:7+r()%14,live:4+r()%10,reason:r()%2?"reclaim":"compress"});
    }
    let s=0,b=0;
    for(const x of shapes)if(picked.length<c&&s+x.src<=cb&&b+x.live<=sb){picked.push(x);s+=x.src;b+=x.live}
    const forecast=(xs)=>{
      let saving=0, gained=0;
      for(const t of [0,1]){
        const gs=xs.filter(x=>x.t===t);
        const size=gs.reduce((a,g)=>a+g.live,0);
        saving+=gs.length-Math.ceil(size/target);
        gained+=gs.filter(g=>g.reason!=="merge").length;
      }
      return [saving,gained];
    };
    const merge=picked.filter(x=>x.reason==="merge");
    const solo=merge.length===1?merge[0]:null, scope=solo&&picked.filter(x=>x.t===solo.t).length===1;
    const stock=forecast(picked);
    const never=forecast(solo?picked.filter(x=>x!==solo):picked);
    const guarded=forecast(scope?picked.filter(x=>x!==solo):picked);
    if(solo&&stock[0]===0)row.stockZeroWaste++;
    if(solo&&stock[0]>never[0])row.allSingletonWrong++;
    if(scope){
      row.scopedDrops++;row.scopedSourceBytes+=solo.src;row.scopedWrites+=solo.live;
      if(stock[0]!==guarded[0]||stock[1]!==guarded[1])row.scopeWrong++;
    }
    if(solo&&!scope&&stock[0]===0)row.sameTierNoFileGain++;
    row.n++;
  }
  assert.equal(row.scopeWrong,0);
  out[mode]=row;
}
console.log(JSON.stringify(out,null,2));
