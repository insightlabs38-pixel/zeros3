/** Replay exact native per-record sizes; does not simulate actual repack. */
import {readFileSync} from "node:fs";
const log=readFileSync(process.argv[2],"utf8");
const packs=new Map();
const budget=1536*1024;
function packFor(k){if(!packs.has(k))packs.set(k,{rows:[]});return packs.get(k);}
for(const line of log.split("\n")){
 const m=line.match(/\b(record|pack) family=([^ ]+) order=([^ ]+) (.*)$/);if(!m)continue;
 const p=packFor(m[2]+"/"+m[3]);
 const d=Object.fromEntries(m[4].split(" ").filter(x=>x.includes("=")).map(x=>{const [k,v]=x.split("=");return [k,Number(v)];}));
 if(m[1]==="record")p.rows.push(d);else {const {rows:declared,...rest}=d;Object.assign(p,{...rest,declared});}
}
if(packs.size!==6)throw Error("missing native pack receipts");
function rng(seed){return ()=>{seed|=0;seed=seed+0x6D2B79F5|0;let t=Math.imul(seed^seed>>>15,1|seed);t=t+Math.imul(t^t>>>7,61|t)^t;return ((t^t>>>14)>>>0)/4294967296;};}
function estimate(p,policy,seed,threshold){
 const presented=p.rows.filter(x=>x.size<=512*1024);
 const scoped=presented.reduce((a,b)=>a+b.size,0);
 const target=p.bytes*threshold-p.reclaimable;
 let saved=0,used=0;
 const infer=(guess)=>({guess:guess>=target,used,bounds:false});
 if(policy==="prefix"){
  for(const row of presented){if(used>=budget)break;used+=row.size;saved+=row.saved;}
  return infer(used? (p.logical*saved/used):0);
 }
 if(policy==="centers"){
  const cuts=[0,Math.floor(scoped/3),scoped-Math.floor(scoped/3),scoped];
  const inGroup=[0,0,0],outGroup=[0,0,0];
  let pos=0;
  for(const row of presented){
   const mid=pos+row.size/2;pos+=row.size;
   const i=mid>=cuts[2]?2:mid>=cuts[1]?1:0;
   const center=(cuts[i]+cuts[i+1])/2;
   if(Math.abs(mid-center)>=budget/6||inGroup[i]+row.size>budget/3)continue;
   inGroup[i]+=row.size;outGroup[i]+=row.saved;used+=row.size;
  }
  saved=outGroup.reduce((a,x,i)=>a+(inGroup[i]?x/inGroup[i]*(cuts[i+1]-cuts[i]):0),0);
  return infer(saved);
 }
 const random=rng(seed);
 const cdf=[];let cum=0;
 for(const row of presented){cum+=row.size;cdf.push(cum);}
 const max=Math.max(...presented.map(x=>x.size));
 // Fixed draw count does not depend on encoding values or sampled lengths.
 const draws=max?Math.floor(budget/max):0;
 const seen=new Set();
 let sum=0,n=0,sq=0;
 for(let j=0;j<draws;j++){
  const offset=random()*scoped;
  const i=cdf.findIndex(x=>x>offset);if(i<0)throw Error("selection");
  const row=presented[i],f=row.saved/row.size;
  if(!seen.has(i)){seen.add(i);used+=row.size;saved+=row.saved;}
  sum+=f;sq+=f*f;n++;
  if(policy==="bounded"){
   if(saved>=target)return {guess:true,used,bounds:true};
   if(saved+p.logical-used<target)return {guess:false,used,bounds:true};
  }
 }
 if(policy==="bounded")return {guess:null,used,bounds:false};
 if(policy==="guarded"){
  // Deliberately empirical, not advertised as a confidence interval:
  // a conservative ambiguity band with fixed minimum half-width.
  if(n<3)return {guess:null,used,bounds:false};
  const estimate=sum/n*scoped;
  const sem=Math.sqrt(Math.max(0,(sq-sum*sum/n)/(n-1))/n)*scoped;
  if(Math.abs(estimate-target)<=Math.max(p.bytes*0.06,1.5*sem))return {guess:null,used,bounds:false};
  return infer(estimate);
 }
 return infer(n?sum/n*scoped:0);
}
for(const [name,p] of packs){
 if(p.rows.length!==p.declared||p.rows.reduce((n,x)=>n+x.size,0)!==p.logical||p.rows.reduce((n,x)=>n+x.saved,0)!==p.saved||p.rows.some(x=>x.saved<0))throw Error(name);
 console.log(name,JSON.stringify({pack:p.bytes,records:p.rows.length,compressionOracle:(p.saved+p.reclaimable)/p.bytes}));
 for(const threshold of [0.25,0.28,0.29,0.30,0.35,0.40,0.45]){
  const actual=(p.saved+p.reclaimable)>=p.bytes*threshold;
  const out={actual};
  for(const q of ["prefix","centers","random","guarded","bounded"]){
   let yes=0,no=0,hold=0,total=0,badWrites=0,missed=0;
   const count=(q==="prefix"||q==="centers")?1:256;
   for(let i=0;i<count;i++){
    const m=estimate(p,q,24401+101*i,threshold);
    if(m.guess===null)hold++;else if(m.guess)yes++;else no++;
    if(m.guess===true&&!actual)badWrites+=p.bytes-p.reclaimable-p.saved;
    if(m.guess===false&&actual)missed+=p.reclaimable+p.saved;
    total+=m.used;
   }
   out[q]={yes,no,hold,meanProbe:Math.round(total/count),meanWrongWriteProxy:Math.round(badWrites/count),meanMissedPayload:Math.round(missed/count)};
  }
  console.log(threshold,JSON.stringify(out));
 }
}
