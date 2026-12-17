"use strict";
const assert=require("node:assert/strict");
function experiment(seed,ttl,witness,shape){
  let next=seed;
  const rand=()=>((next=Math.imul(next,1103515245)+12345>>>0)>>>12);
  let pending=[], scans=0, scanAt=-1, lastCollect=0, schedule=[], n=0, delays=0, worst=0, delayed=0;
  for(let t=0;t<512;t++){
    const r=rand(), r2=rand(); // identical trace across policies
    const arrival=(shape==="burst"&&t%47<4)?r%3===0:r%61===0;
    if(arrival){pending.push(t); if(witness==="complete"||witness==="usually"&&r2%7!==0)scanAt=-1;}
    // A new process starts with no negative memo.
    if(r2%509===0)scanAt=-1;
    if(t-lastCollect<15)continue;
    if(scanAt>=0&&t-scanAt<ttl)continue;
    scans++;
    if(!pending.length){scanAt=t;continue;}
    for(const added of pending){
      const lag=t-added; schedule.push([added,t]);
      n++; delays+=lag; worst=Math.max(lag,worst); delayed+=Number(lag>0);
    }
    pending=[]; lastCollect=t; scanAt=-1;
  }
  return {scans,n,delays,worst,delayed,pending:pending.length, signature:JSON.stringify(schedule)};
}
const result={};
for(const shape of ["quiet","burst"]){
 for(const ttl of [1,4,16,60]){
  for(const witness of ["none","usually","complete"]){
   const row={scans:0,processed:0,delta:0,maxDifferenceInWorldWorstDelay:0,extraPending:0,nonidentical:0};
   for(let seed=1;seed<=2048;seed++){
    const stock=experiment(seed,1,"none",shape), candidate=experiment(seed,ttl,witness,shape);
    if(witness==="complete"){
      assert.equal(stock.n,candidate.n);
      assert.equal(stock.delays,candidate.delays);
      assert.equal(stock.pending,candidate.pending);
      assert.equal(stock.signature,candidate.signature);
    }
    row.scans+=candidate.scans;
    row.processed+=candidate.n;
    row.delta+=candidate.delays-stock.delays;
    row.maxDifferenceInWorldWorstDelay=Math.max(row.maxDifferenceInWorldWorstDelay,candidate.worst-stock.worst);
    row.extraPending+=candidate.pending-stock.pending;
    row.nonidentical+=Number(stock.signature!==candidate.signature||stock.pending!==candidate.pending);
   }
   result[[shape,ttl,witness].join("/")]=row;
  }
 }
}
console.log(JSON.stringify(result,null,2));
