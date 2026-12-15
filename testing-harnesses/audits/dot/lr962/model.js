"use strict";
const MiB=1<<20, budget=32*MiB, maxrows=2<<20, payloadLimit=256*MiB, batch=4096;
const choices=[["tiny",6],["short",96],["middle",512],["wide",4096]];
const ceil=(n,d)=>Math.ceil(n/d);
// Return exactly the model's row count, first in-memory run and full run list.
// Same 48 B charge, 4,096 rows per later run and 30 B per stock run header.
function geom(width,n){
  if(n>maxrows||width*n>payloadLimit)throw Error("fixture limits");
  const first=Math.min(n,Math.floor(budget/(width+48)));
  if(first===n)return {first,n,runs:[],payload:width*n,firstTraffic:0};
  const rows=Array(ceil(n-first,batch)).fill(batch);
  rows[rows.length-1]-=rows.length*batch-(n-first);
  if(first)rows.unshift(first);
  return {first,n,runs:rows.map(x=>x*(width+30)),payload:width*n,firstTraffic:2*first*width};
}
// Minimize intermediate merge traffic with final fan-in f: for the
// first step merge only enough runs to leave a congruent full f-ary
// tree, then shortest first. Counts reads + writes, excluding final.
function extra(runs,f){
  const a=[...runs]; let cost=0;
  while(a.length>f){
    a.sort((x,y)=>x-y);
    const k=2+((a.length-f-1)%(f-1));
    const m=a.splice(0,k).reduce((x,y)=>x+y,0);
    a.push(m);cost+=2*m;
  }
  return cost;
}
const out=[];
for(const [shape,w] of choices){
  const n=Math.min(maxrows,Math.floor(payloadLimit/w));
  const a=geom(w,n);
  const runs=a.runs.length;
  const initialBytes=a.runs.reduce((x,y)=>x+y,0);
  out.push({shape,width:w,records:n,firstRecords:a.first,runs,firstTrafficAvoided:a.firstTraffic,
    cursorBuffers:runs*4096,stockRunFD:runs,packedRunFD:Number(runs>0),runBytes:initialBytes,
    extraMergeFD32:extra(a.runs,32),extraMergeFD64:extra(a.runs,64),
    extraMergeFD128:extra(a.runs,128),pointerPayloadIOMinusStock:16*n-2*a.payload});
}
console.log(JSON.stringify(out,null,2));
