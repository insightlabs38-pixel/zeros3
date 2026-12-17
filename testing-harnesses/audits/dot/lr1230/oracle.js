"use strict";
const assert=require("node:assert/strict");
function rng(seed){return ()=>{seed=(Math.imul(1664525,seed)+1013904223)>>>0;return seed}}
function worlds(){
 const out=[];
 for(const mode of ["aligned","scattered","oversize","late-pin"]){
 for(let i=0;i<512;i++){
  const r=rng(19831+i+100000*["aligned","scattered","oversize","late-pin"].indexOf(mode));
  const cap=3+r()%3,budget=20+r()%19,stage=9+r()%13;
  const cohorts=Array.from({length:4},(_,g)=>{
   const n=mode==="oversize"&&g===0?cap+1:2+r()%3;
   const members=Array.from({length:n},(_,m)=>{
    const src=4+r()%10,live=1+r()%Math.min(src-1,7),gain=mode==="aligned"?({0:33,1:26,2:20,3:10}[g]+r()%4):2+r()%35;
    return {id:g*16+m,g,src,live,gain};
   });
   return {g,members,size:members.reduce((a,m)=>a+m.src,0)+1,block:mode==="late-pin"&&g===0?2:0};
  });
  out.push({mode,cap,budget,stage,cohorts});
 }}
 return out;
}
function feasible(p,sel,w){
 return sel.length<w.cap&&sel.reduce((a,m)=>a+m.src,0)+p.src<=w.budget&&sel.reduce((a,m)=>a+m.live,0)+p.live<=w.stage;
}
function run(w,policy){
 const done=new Set(), released=new Set();
 let one=0,spaceTime=0,written=0,stranded=0;
 for(let t=0;t<4;t++){
  // Any current pin is known before the pass, never used to authorize retire.
  // A late known pin prevents group release, models an unrelated retention lag.
  const remain=g=>g.members.filter(m=>!done.has(m.id));
  const open=w.cohorts.filter(g=>!released.has(g.g));
  const xs=open.flatMap(remain).sort((a,b)=>b.gain/b.src-a.gain/a.src||b.gain-a.gain||a.id-b.id);
  const sel=[];
  if(policy==="cohort-first"){
   const ranks=open.slice().sort((a,b)=>b.size-a.size||a.g-b.g);
   for(const g of ranks){
    if(g.block>t)continue;
    const probe=sel.slice(), missing=remain(g);
    for(const m of missing){if(!feasible(m,probe,w))break;probe.push(m)}
    if(probe.length===sel.length+missing.length)sel.push(...missing);
   }
  }
  for(const m of xs)if(!sel.includes(m)&&feasible(m,sel,w))sel.push(m);
  assert(sel.length<=w.cap);
  assert(sel.reduce((a,m)=>a+m.src,0)<=w.budget);
  assert(sel.reduce((a,m)=>a+m.live,0)<=w.stage);
  let step=0;
  for(const m of sel){assert(!done.has(m.id));done.add(m.id);written+=m.live}
  for(const g of open)if(g.block<=t&&g.members.every(m=>done.has(m.id))){released.add(g.g);step+=g.size}
  for(const g of open)if(g.block>t)assert(!released.has(g.g));
  if(t===0){one=step;stranded=step===0&&sel.length?sel.reduce((a,m)=>a+m.live,0):0}
  let held=w.cohorts.filter(g=>!released.has(g.g)).reduce((a,g)=>a+g.size,0);
  spaceTime+=held;
 }
 return {one,spaceTime,written,stranded};
}
const totals={};
for(const w of worlds()){
 const a=run(w,"member"),b=run(w,"cohort-first");
 const x=totals[w.mode]??={n:0,oneA:0,oneB:0,spaceA:0,spaceB:0,stalledA:0,stalledB:0,better:0,worse:0};
 x.n++;x.oneA+=a.one;x.oneB+=b.one;x.spaceA+=a.spaceTime;x.spaceB+=b.spaceTime;
 x.stalledA+=Number(a.stranded!==0);x.stalledB+=Number(b.stranded!==0);
 x.better+=Number(b.spaceTime<a.spaceTime);x.worse+=Number(b.spaceTime>a.spaceTime);
}
console.log(JSON.stringify(totals,null,2));
