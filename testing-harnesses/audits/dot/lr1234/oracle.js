"use strict";
const assert=require("node:assert/strict");
function random(s){return()=> (s=(Math.imul(s,1664525)+1013904223)>>>0)}
function create(seed,kind,k,n){
  const r=random(seed);
  let roots=[];
  for(let g=0;g<k;g++){
    const one=[];
    const width=kind==="mixed"?n/4+r()%(n-n/4):n;
    for(let i=0;i<width;i++){
      const id=kind==="disjoint"? i*k+g : kind==="near"&&i%19===0?n+i*k+g: kind==="mixed"&&(i+g)%7===0?n+i*k+g:i;
      const size=(kind==="identical"?0:g)%17+128+i%15;
      one.push([id,size]);
    }
    one.sort((a,b)=>a[0]-b[0]);
    roots.push(one);
  }
  return roots;
}
function equality(a,b){return a.length===b.length&&a.every((v,i)=>v[0]===b[i][0]&&v[1]===b[i][1]);}
function earliest(roots){
 const m=new Map();
 for(const root of roots)for(const [id,size] of root)if(!m.has(id))m.set(id,size);
 return Array.from(m).sort((a,b)=>a[0]-b[0]);
}
function baseline(roots,dedupe){
 let retained=0, peak=0, ds=[];
 for(const r of roots){
   peak=Math.max(peak,retained+r.length);
   if(dedupe&&ds.some(s=>equality(s,r)))continue;
   ds.push(r);retained+=r.length;
 }
 const got=earliest(ds);
 return {got,peak:Math.max(peak,ds.length>1?retained*2:retained),writes:ds.length>1?got.length:0};
}
function tiered(roots,dedup){
 let peak=0,writes=0,comparisons=0, live=0;
 const lv=[];
 // Plan two passes, first counts exactly to avoid retaining the sum of
 // overlapping capacities. The simulation stores JS arrays, charges rows
 // as if exact capacity allocated; the other counter accounts for both passes.
 function pair(a,b){
  if(dedup&&equality(a,b))return a;
  let i=0,j=0,out=[];
  while(i<a.length&&j<b.length){
   comparisons+=2;
   if(a[i][0]<b[j][0])out.push(a[i++]);
   else if(a[i][0]>b[j][0])out.push(b[j++]);
   else{out.push(a[i++]);j++;}
  }
  while(i<a.length)out.push(a[i++]);
  while(j<b.length)out.push(b[j++]);
  peak=Math.max(peak,live+out.length); writes+=out.length;
  return out;
 }
 for(const next of roots){
  let carry=next;live+=carry.length;peak=Math.max(peak,live);
  let i=0;
  for(;lv[i];i++){
   const old=lv[i];lv[i]=undefined;
   const res=pair(old,carry);
   live+=res.length-old.length-carry.length;
   carry=res;
  }
  lv[i]=carry;
 }
 let got=[];
 for(let i=lv.length-1;i>=0;i--)if(lv[i]){
  if(!got.length){got=lv[i];continue;}
  const res=pair(got,lv[i]);live+=res.length-got.length-lv[i].length;got=res;
 }
 assert.equal(live,got.length);
 return {got,peak,writes,comparisons};
}
const docs={};
for(const kind of ["identical","near","disjoint","mixed"]){
 for(const k of [3,12,48]){
  const out={trials:0,stockPeak:0,skipPeak:0,mergePeak:0,mergeNoExactPeak:0,stockWrites:0,mergeWrites:0,mergeComparisons:0};
  for(let i=0;i<48;i++){
   const roots=create(i+159,kind,k,256);
   const stock=baseline(roots,false), skip=baseline(roots,true), merged=tiered(roots,true), plain=tiered(roots,false);
   for(const arm of [skip,merged,plain])assert.ok(equality(stock.got,arm.got));
   out.trials++;out.stockPeak+=stock.peak;out.skipPeak+=skip.peak;out.mergePeak+=merged.peak;
   out.mergeNoExactPeak+=plain.peak;out.stockWrites+=stock.writes;out.mergeWrites+=merged.writes;out.mergeComparisons+=merged.comparisons;
  }
  docs[kind+"/"+k]=out;
 }
}
console.log(JSON.stringify(docs,null,2));
