"use strict";
// Fixed-ratio native inspiration only: raw spans 8260 B and fs allocation blocks 4096 B.
// Model keeps each victim as a separate pack deliberately.
const N=7, MAX=(1<<N)-1, sourceCap=220000, stageCap=145000;
const file=n=>n===0?0:80+8260*n;
const disk=n=>Math.ceil(file(n)/4096)*4096;
let state=91741;
const rand=n=>{state=(Math.imul(state,1664525)+1013904223)>>>0;return (state>>>8)%n};
const sum=a=>a.reduce((s,x)=>s+x,0);
const bit=(m,i)=>m>>i&1;
function candidates(old,live,source=sourceCap,stage=stageCap){
 const out=[];
 for(let m=0;m<=MAX;m++){
  let src=0,wr=0,reclaim=0,valid=true;
  for(let i=0;i<N;i++){
   if(live[i]===0){reclaim+=disk(old[i]);continue}
   if(!bit(m,i))continue;
   if(old[i]===live[i]){valid=false;break}
   src+=file(old[i]);wr+=file(live[i]);reclaim+=disk(old[i])-disk(live[i]);
  }
  if(valid&&src<=source&&wr<=stage)out.push({m,src,wr,reclaim,next:old.map((x,i)=>!live[i]||bit(m,i)?live[i]:x)});
 }
 return out
}
function greedy(old,live){
 let order=old.map((_,i)=>i).filter(i=>live[i]>0&&old[i]>live[i]);
 order.sort((i,j)=>(old[j]-live[j])/old[j]-(old[i]-live[i])/old[i]||((old[j]-live[j])-(old[i]-live[i])));
 let m=0,s=0,w=0;
 for(const i of order){const p=file(old[i]),q=file(live[i]);if(s+p>sourceCap||w+q>stageCap)continue;m|=1<<i;s+=p;w+=q}
 const candidate=candidates(old,live).find(x=>x.m===m);if(!candidate)throw Error("stock infeasible");return candidate
}
function outcome(first,final,end){
 let second=null;for(const c of candidates(first.next,final)){
   if(first.reclaim+c.reclaim<end)continue;
   if(!second||c.wr<second.wr||c.wr===second.wr&&c.reclaim>second.reclaim){second=c}
 }
 return second&&{cost:first.wr+second.wr, space:first.reclaim+second.reclaim}
}
function policy(choices,stock,final,end){
 let best=null;
 for(const first of choices){const score=outcome(first,final,end);if(!score)continue;
  if(!best||score.cost<best.score.cost||score.cost===best.score.cost&&(first.reclaim>best.first.reclaim||first.reclaim===best.first.reclaim&&first.m<best.first.m))best={first,score};
 }
 return best?.first||stock
}
const counts={exact:{better:0,worse:0,tie:0,deadline:0},
  underestimate:{better:0,worse:0,tie:0,deadline:0},
  overestimate:{better:0,worse:0,tie:0,deadline:0}, misplaced:{better:0,worse:0,tie:0,deadline:0},
  noFloorExact:{better:0,worse:0,tie:0,deadline:0,firstCutMiss:0}};
const samples={};let n=0;
for(let x=0;x<160;x++){
 const old=Array.from({length:N},()=>3+rand(9));
 const l=old.map(t=>t-1-rand(t-1));
 const release=l.map(t=>rand(4)===0?0:rand(t+1));
 const final=l.map((v,i)=>v-release[i]);
 const under=l.map((v,i)=>v-Math.floor(release[i]/2));
 const over=final.map(v=>Math.max(0,v-1));
 const misplaced=l.map((v,i)=>Math.max(0,v-release[(i+1)%N]));
 const stock=greedy(old,l), floor=Math.floor(stock.reclaim/8192)*8192;
 const stockNext=candidates(stock.next,final);
 const max=Math.max(...stockNext.map(p=>stock.reclaim+p.reclaim));
 const end=Math.floor((max*0.82)/4096)*4096;
 const base=outcome(stock,final,end);if(!base)throw Error("fixture infeasible");
 n++;
 const all=candidates(old,l), guarded=all.filter(p=>p.reclaim>=floor);
 for(const [m,pred] of Object.entries({exact:final,underestimate:under,overestimate:over,misplaced,noFloorExact:final})){
  const row=counts[m],first=policy(m==="noFloorExact"?all:guarded,stock,pred,end);
  if(first.reclaim<floor){if(m!=="noFloorExact")throw Error("floor");row.firstCutMiss++}
  const q=outcome(first,final,end);
  if(!q){row.deadline++;samples[m]??={old,l,final,floor,end,stock:stock.m,first:first.m,base};continue}
  const d=q.cost-base.cost;
  row[d<0?"better":d>0?"worse":"tie"]++;
  if(m==="exact"&&d>0)throw Error("exact should beat baseline");
  if(d>0){samples[m+"worse"]??={old,l,final,floor,end,stock:stock.m,first:first.m,base,q}}
 }
}
console.log(JSON.stringify({n,counts,samples},null,2));
