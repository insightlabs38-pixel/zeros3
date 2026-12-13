"use strict";
// Exact repetition suppression. The PRNG only selects IDs for workload shape;
// all placements check complete IDs and lengths. This models row/capacity
// costs, not CPU, process RSS, digests or any published format.
const N=100000,W=2048,K=1024;
function seq(seed){
  let x=seed>>>0;
  return ()=>{x^=x<<13;x^=x>>>17;x^=x<<5;return x>>>0};
}
function row(i,len=4096){return [i,len]}
const modes={
  unique:(i,r)=>row(i),
  clustered:(i,r)=>row(Math.floor(i/42)%512),
  scattered8k:(i,r)=>row(r()%8192),
  early_repeat:(i,r)=>row(i<2048?i%8:i),
  late_repeat:(i,r)=>row(i>=N/2?i%8:i),
  cycling:(i,r)=>row(Math.floor(i/W)%2?i%8:i),
};
const hash=(a)=>Math.imul((a[0]^(a[0]>>>13))>>>0,0x9e3779b1)>>>0;
function add(rows,output,k=K) {
  const seen=Array(k);
  let removed=0;
  for(const v of rows) {
    const h=hash(v)&(k-1), p=seen[h];
    if(p&&p[0]===v[0]&&p[1]===v[1]){removed++;continue}
    seen[h]=v;
    if(output)output.push(v);
  }
  return removed;
}
function compact(ts) {
  const out=new Map();
  for(const [k,l] of ts) {
    if(out.has(k)&&out.get(k)!==l) throw new Error("contradictory length");
    out.set(k,l);
  }
  return JSON.stringify([...out].sort((a,b)=>a[0]-b[0]));
}
function process(rows,mode) {
  let out=[],checked=0,windows=0;
  function test(ws) {
    const a=[];
    for(let k=0;k<ws.length;k+=8)a.push(ws[k]);
    checked+=a.length;return add(a,null,128)*4>=a.length;
  }
  if(mode==="stock")out=rows;
  if(mode==="initial"){checked=256;if(add(rows.slice(0,256),null,128)>=20){add(rows,out); windows=Math.ceil(rows.length/W)}else out=rows}
  if(mode==="epoch"){for(let j=0;j<rows.length;j+=W){
    const ws=rows.slice(j,j+W);
    if(test(ws)){add(ws,out);windows++}
    else out.push(...ws);
  }}
  if(mode==="always"){add(rows,out);windows=Math.ceil(rows.length/W)}
  return {rows:out.length,descBytes:out.length*36,checked,windows,exact:compact(out)===compact(rows)};
}
const results={};
for(const [k,f] of Object.entries(modes)){
 const r=seq(0x787bab);const rows=Array.from({length:N},(_,i)=>f(i,r)); 
 results[k]=Object.fromEntries(["stock","initial","epoch","always"].map(m=>[m,process(rows,m)]));
}
// Repeated descriptors may be collapsed, but different lengths must survive
// to the ordinary planner's rejection.
for(const m of ["stock","initial","epoch","always"]){
 let rejected=false;
 try{process(Array.from({length:N},(_,i)=>row(9,i===4097?4128:4096)),m)}catch(e){rejected=e.message==="contradictory length"}
 if(!rejected)throw Error("lost contradictory length "+m);
}
console.log(JSON.stringify(results,null,2));
