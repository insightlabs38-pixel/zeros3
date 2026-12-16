#!/usr/bin/env node
const fs=require("node:fs");
const run=(function run(geometry){
const gaps=geometry.map(g=>g.filter_lengths.reduce((a,b)=>a+b,0));
function draws(seed,shape) {
  let x=seed>>>0;
  const rand=n=>{ x^=x<<13; x^=x>>>17; x^=x<<5; return (x>>>0)%n; };
  const out=[];
  for(let i=0;i<4096;i++){
    const hot=(i>>>7)%2, file=rand(2), broad=rand(100), header=rand(100);
    if(shape==="competition" && i%3===1){out.push([2,rand(24),0]);continue;}
    const id=shape==="rotation" ? (hot*20+(broad<85?rand(4):rand(20))) : (broad<85?rand(6):rand(40));
    out.push([file,id,header<(shape==="rotation"?85:70)?64:0]);
  }
  return out;
}
function sim(ops, type, budget){
 let L=new Map(), used=0, reads=0, bytes=0, peak=0, competing=0;
 for(const [f,i,h] of ops){
  const isData=f===2,w=isData?32768:geometry[f].filter_lengths[i];
  let keys, admission, cost;
  if(isData)keys=[`D:${i}`],admission=keys[0],cost=w;
  else if(type==="stock-whole")keys=[`W:${f}`],admission=keys[0],cost=gaps[f];
  else if(type==="split-whole")keys=[`F:${f}:${i}`],admission=keys[0],cost=w;
  else{
    const full=`F:${f}:${i}`,header=`H:${f}:${i}`;
    keys=h?[full,header]:[full];admission=h?header:full;cost=h?Math.min(h,w):w;
  }
  const hit=keys.find(k=>L.has(k));
  if(hit){const n=L.get(hit); L.delete(hit); L.set(hit,n); continue;}
  reads++; if(isData)competing++;
  bytes+=isData?w:type==="stock-whole"||type==="stock-clip"?gaps[f]:w;
  cost+=192; if(cost>budget)continue;
  if(!isData&&admission[0]==="F"){
     const prev=`H:${f}:${i}`;
     if(L.has(prev)){used-=L.get(prev);L.delete(prev);}
  }
  while(used+cost>budget){const old=L.keys().next().value;used-=L.get(old);L.delete(old);}
  L.set(admission,cost);used+=cost;peak=Math.max(peak,used);
 }
 return {reads, bytes, peak, competing};
}
const out=[];
for(const shape of ["stable","rotation","competition"])for(const budget of [0,65536,262144,1048576,2097152]){
 let entries={};
 for(const policy of ["stock-whole","stock-clip","split-whole","split-clip"]){
  const vals=Array.from({length:9},(_,i)=>sim(draws(i+2004,shape),policy,budget));
  entries[policy]=Object.fromEntries(Object.keys(vals[0]).map(k=>[k,vals.map(v=>v[k]).sort((a,b)=>a-b)[4]]));
 }
 out.push({shape,budget,entries});
}
const once=[[0,1,64],[0,1,64],[0,1,0],[0,1,64]];
if(sim(once,"split-clip",100000).reads!==2||sim(once,"split-whole",100000).reads!==1||sim(once,"stock-whole",0).bytes!==4*gaps[0])throw Error("cold and clip controls");
return out;
});
console.log(JSON.stringify(run(JSON.parse(fs.readFileSync(process.argv[2],"utf8"))),null,2));
