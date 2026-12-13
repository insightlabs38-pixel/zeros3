"use strict";
function exact(a,b,cost){
 const w=b.length+1,dp=new Float64Array((a.length+1)*w);
 for(let i=1;i<=a.length;i++)for(let j=1;j<=b.length;j++){
  const p=i*w+j;
  dp[p]=Math.max(dp[p-1],dp[p-w],a[i-1]===b[j-1]?cost[a[i-1]]+dp[p-w-1]:0);
 }
 return {value:dp[dp.length-1],cells:dp.length};
}
function sparse(a,b,cost,maxPairs=1<<22){
 const pos=new Map();
 for(let j=0;j<b.length;j++){let list=pos.get(b[j]);if(!list)pos.set(b[j],list=[]);list.push(j)}
 let pairs=0;for(const c of a){pairs+=pos.get(c)?.length||0;if(pairs>maxPairs)return {pairs,skipped:true}}
 const bits=new Int32Array(b.length+1), nodes=[{pi:-1,pj:-1,prev:-1,score:0}];
 function best(n){
  let id=0;
  for(;n>0;n-=n&-n){const x=bits[n];if(nodes[x].score>nodes[id].score)id=x}
  return id;
 }
 for(let i=0;i<a.length;i++){
  const p=pos.get(a[i]);
  if(!p)continue;
  // Descending B positions prevent a match from this same A row
  // from becoming its own predecessor.
  for(let k=p.length-1;k>=0;k--){
   const j=p[k],prev=best(j),score=nodes[prev].score+cost[a[i]];
   if(nodes[best(j+1)].score>=score)continue;
   const id=nodes.push({pi:i,pj:j,prev,score})-1;
   for(let m=j+1;m<bits.length;m+=m&-m){if(nodes[bits[m]].score<score)bits[m]=id}
  }
 }
 const id=best(b.length);const matched=[];for(let k=id;k>0;k=nodes[k].prev)matched.push([nodes[k].pi,nodes[k].pj]);
 matched.reverse();
 let score=0,pi=-1,pj=-1;
 for(const [i,j]of matched){if(i<=pi||j<=pj||a[i]!==b[j])throw Error("invalid path");pi=i;pj=j;score+=cost[a[i]]}
 if(score!==nodes[id].score)throw Error("wrong recovered score");
 return {value:score,pairs,nodes:nodes.length,indexCells:bits.length,matched};
}
let state=0x795fab;
const random=(max)=>{state^=state<<13;state^=state>>>17;state^=state<<5;return (state>>>0)%max};
const seq=(o,n)=>Array.from({length:n},(_,i)=>o+i),count=1500;
const cost=seq(0,5000).map(()=>1+random(1<<18));
const scenarios=[
 ["half-rotation",seq(0,count),seq(750,750).concat(seq(0,750))],
 ["displaced-real-size",seq(0,count),seq(1560,270).concat(seq(0,count))],
 ["skewed-repeat",seq(0,760).map(x=>x%9),seq(0,840).map(x=>(x*7)%9)],
 ["equal-stress",Array(1600).fill(7),Array(1600).fill(7),65536]
];
for(let k=0;k<128;k++){
 const card=1+random(64),a=seq(0,1+random(96)).map(()=>random(card)),b=seq(0,1+random(96)).map(()=>random(card));
 scenarios.push(["small-"+k,a,b]);
}
const result=[];
for(const [name,a,b,cap] of scenarios){
 const p=sparse(a,b,cost,cap);
 if(p.skipped){result.push({name,skipped:true,pairsUntilCutoff:p.pairs});continue}
 const q=exact(a,b,cost);
 if(p.value!==q.value)throw Error("score mismatch "+name+" "+p.value+" "+q.value);
 const {matched,...m}=p;
 result.push({name,...q,...m,matches:matched.length});
}
console.log(JSON.stringify(result,null,2));
