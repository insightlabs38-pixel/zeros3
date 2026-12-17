console.log(JSON.stringify((function(){
// LR1226: daily cold retire prediction stress, measured MA4966 geometry.
const sizes=[63556,81692,81692,81692,81692,81692], floor=131072,N=sizes.length;
const full=[sizes.map((_,i)=>i)],separate=sizes.map((_,i)=>[i]);
function gen(next, groups){
 if(next===N)return [groups];
 const out=gen(next+1,[...groups,[next]]);
 for(let i=0;i<groups.length;i++)out.push(...gen(next+1,groups.map((g,j)=>j===i?[...g,next]:g)));
 return out;
}
const parts=gen(0,[]).map(p=>({p,bytes:p.map(g=>Math.max(floor,g.length===1?sizes[g[0]]:g.reduce((a,k)=>a+sizes[k],641)))}));
const plain=parts[0];
if(plain.p.length!==6||parts.length!==203)throw Error("partition order");
const all=parts.find(x=>x.p.length===1);
let state=1226;
const U=n=>{state=(Math.imul(state,1664525)+1013904223)>>>0;return (state>>>9)%n;};
const H=365, min=30, grace=7, req=320000;
function cost(a,ages){
 let value=0;
 for(let k=0;k<a.p.length;k++){
  let m=0;
  for(const i of a.p[k])m=Math.max(m,ages[i]);
  value+=a.bytes[k]*Math.min(H,Math.max(min,m+grace))+req;
 }
 return value;
}
const drawPinned=()=> {let x=sizes.map(()=>5+U(18));x[U(N)]=250+U(116);return x;};
const shape=[
 ["coherent",()=> {const d=20+U(80);return sizes.map(()=>d+U(8));}],
 ["two-stream",()=> sizes.map((_,i)=>i%2?75+U(35):6+U(24))],
 ["one-pin",drawPinned],
 ["missed-pin",drawPinned],
 ["unstructured",()=> sizes.map(()=>10+U(255))],
];
let rows=[];
for(const [name,draw] of shape)for(const error of [0,7,30,60,120]){
 const o={name,error,cases:384,greedyLoss:0,guardedLoss:0,guardSwitch:0,fullLoss:0,maxRegret:0,oracleSavings:0,greedySavings:0,guardSavings:0};
 for(let i=0;i<o.cases;i++){
  const a=draw();
  const q=a.map(d=>Math.min(365,Math.max(0,d+U(2*error+1)-error)));
  if(name==="missed-pin")q[a.indexOf(Math.max(...a))]=5+U(18);
  const lo=q.map(d=>Math.max(0,d-error)), hi=q.map(d=>Math.min(365,d+error));
  const calibrated=!a.some((d,j)=>d<lo[j]||d>hi[j]);
  if(name!=="missed-pin"&&!calibrated)throw Error("lost the base policy");
  let chosen=plain,v=cost(plain,q),known=Infinity;
  for(const p of parts){
   const predict=cost(p,q);
   if(predict<v){v=predict;chosen=p;}
   known=Math.min(known,cost(p,a));
  }
  const realPlain=cost(plain,a), actual=cost(chosen,a);
  const guarded=chosen!==plain && cost(chosen,hi)<cost(plain,lo);
  if(calibrated&&guarded&&actual>=realPlain)throw Error("monotonic guard");
  o.guardSwitch+=+guarded;
  o.greedyLoss+=+(actual>realPlain);
  o.guardedLoss+=+(guarded&&actual>realPlain);
  o.fullLoss+=+(cost(all,a)>realPlain);
  o.maxRegret=Math.max(o.maxRegret,actual-known);
  o.oracleSavings+=realPlain-known;
  o.greedySavings+=realPlain-actual;
  o.guardSavings+=realPlain-(guarded?actual:realPlain);
 }
 rows.push(o);
}
return rows;
})(),null,2));
