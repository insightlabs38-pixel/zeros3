"use strict";
// Two verification streams: a chunk can be read only in the stream's
// logical order. Rearranging streams must not rearrange any one stream.
function alignByOffset(a,b,sizes){
  let i=0,j=0,x=0,y=0;const plan=[];
  while(i<a.length||j<b.length){
    if(j===b.length||i<a.length&&x<=y){plan.push([0,a[i]]);x+=sizes[a[i++]]}
    else{plan.push([1,b[j]]);y+=sizes[b[j++]]}
  }
  return plan;
}
function matchedSchedule(a,b,cost){
  const n=a.length,m=b.length,stride=m+1,dp=new Float64Array((n+1)*stride);
  for(let i=n-1;i>=0;i--)for(let j=m-1;j>=0;j--){
    let t=Math.max(dp[(i+1)*stride+j],dp[i*stride+j+1]);
    if(a[i]===b[j])t=Math.max(t,cost[a[i]]+dp[(i+1)*stride+j+1]);
    dp[i*stride+j]=t;
  }
  let i=0,j=0,matches=0;const plan=[];
  while(i<n||j<m){
    if(i<n&&j<m&&a[i]===b[j]&&dp[i*stride+j]===cost[a[i]]+dp[(i+1)*stride+j+1]){
      plan.push([0,a[i++]],[1,b[j++]]);matches++;
    }else if(j===m||i<n&&dp[(i+1)*stride+j]>=dp[i*stride+j+1])plan.push([0,a[i++]]);
    else plan.push([1,b[j++]]);
  }
  return {plan,matched:dp[0],matches};
}
function same(input,plan,side){
  const x=plan.filter(p=>p[0]===side).map(p=>p[1]);
  return x.length===input.length&&x.every((v,i)=>input[i]===v);
}
function price(plan,sizes,cost,budget){
  const next=new Int32Array(plan.length),first=new Int32Array(sizes.length);
  const never=plan.length;
  first.fill(never);
  for(let i=plan.length-1;i>=0;i--){
    const c=plan[i][1];next[i]=first[c];first[c]=i;
  }
  const held=new Map();let used=0,peak=0,reads=0,bytes=0;
  for(let i=0;i<plan.length;i++){
    const c=plan[i][1];if(held.has(c)){held.delete(c);used-=sizes[c]}else{reads++;bytes+=cost[c]}
    if(next[i]===never||sizes[c]>budget)continue;
    held.set(c,next[i]);used+=sizes[c];
    while(used>budget){
      let worst=-1,at=-1;for(const [k,next]of held)if(next>at){at=next;worst=k}
      held.delete(worst);used-=sizes[worst];
    }
    peak=Math.max(peak,used);
  }
  return {reads,bytes,peak};
}
function seq(a,n){return Array.from({length:n},(_,i)=>a+i)}
let x=0x793fab;
function next(n){x^=x<<13;x^=x>>>17;x^=x<<5;return (x>>>0)%n}
const logical=seq(0,2600).map(()=>16*1024+next(240*1024));
const stored=logical.map((v,i)=>Math.max(200,Math.floor(v*[1,.36,.7,1][i%4])));
const A=seq(0,320),B=seq(320,320),C=seq(640,320),Z=seq(960,160),Y=seq(1120,160);
const shapes={
 disjoint:[A,B],
 identical:[A,A],
 rotated:[A.concat(B),B.concat(A)],
 "three-block-rotation":[A.concat(B,C),C.concat(A,B)],
 displaced:[A.concat(B),Z.concat(A,Y,B)],
 "scattered-edits":[A.concat(B),A.concat(B).map((v,i)=>i%13===0?1200+i:v)],
 "repeated-blocks":[A.concat(B,A),B.concat(A,B)],
};
const report=[];
for(const [name,[a,b]] of Object.entries(shapes)){
  const baseline=alignByOffset(a,b,logical), plan=matchedSchedule(a,b,stored);
  for(const p of [baseline,plan.plan])if(!same(a,p,0)||!same(b,p,1))throw Error("reordered member");
  for(const budget of [1,8,32,64].map(x=>x<<20)){
    const before=price(baseline,logical,stored,budget),after=price(plan.plan,logical,stored,budget);
    if(before.peak>budget||after.peak>budget)throw Error("capacity exceeded");
    report.push({name,budget,before,after,matched:plan.matched});
  }
}
console.log(JSON.stringify(report,null,2));
