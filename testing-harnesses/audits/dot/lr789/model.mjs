"use strict";
// Small finite-horizon resident-byte problem. This is a policy model, not
// a ZeroS3 timing, a production trace, or a claim of byte-optimal heuristics.
function evaluate(trace,sizes,capacity,policy,metric) {
  const n=trace.length, next=new Int32Array(n), first=new Int32Array(sizes.length);
  first.fill(n);
  for(let i=n-1;i>=0;i--){next[i]=first[trace[i]]; first[trace[i]]=i}
  const active=new Map(); let bytes=0, misses=0, missBytes=0;
  const value=(k,t,q)=>(metric==="reads"?1:sizes[k])/(1+t-q);
  for(let q=0;q<n;q++){
    const k=trace[q],old=active.get(k); if(old!=null){active.delete(k);bytes-=sizes[k]} else {misses++;missBytes+=sizes[k]}
    if(next[q]===n||sizes[k]>capacity) continue;
    if(policy==="far"){
      active.set(k,next[q]);bytes+=sizes[k];
      while(bytes>capacity){
        let kEv=-1,p=-1;
        for(const [item,at] of active)if(at>p){p=at;kEv=item}
        active.delete(kEv);bytes-=sizes[kEv];
      }
    }else{
      let remaining=Math.max(0,bytes+sizes[k]-capacity),victims=[],cost=0;
      if(remaining){
        // A bounded alternative hypothesis: compare an admission with its
        // *combined* displacement cost, not with the first victim alone.
        const can=[...active].sort((x,y)=>(value(x[0],x[1],q)/sizes[x[0]])-(value(y[0],y[1],q)/sizes[y[0]]));
        for(const [item,at] of can){
          victims.push(item);cost+=value(item,at,q);remaining-=sizes[item];
          if(remaining<=0)break;
        }
        if(value(k,next[q],q)<=cost)continue;
      }
      for(const item of victims){active.delete(item);bytes-=sizes[item]}
      active.set(k,next[q]);bytes+=sizes[k];
    }
  }
  return {misses,missBytes};
}
function shortest(trace,sizes,capacity,metric){
  const max=1<<sizes.length, weights=new Int32Array(max);
  for(let m=1;m<max;m++){const bit=m&-m,id=31-Math.clz32(bit);weights[m]=weights[m^bit]+sizes[id]}
  let dp=new Map([[0,0]]);
  for(const k of trace){
    const bit=1<<k, dp2=new Map();
    for(const [prev,prior] of dp){
      const score=prior+((prev&bit)?0:metric==="reads"?1:sizes[k]),possible=prev|bit;
      for(let m=possible;;m=(m-1)&possible){
        if(weights[m]<=capacity&&(!dp2.has(m)||dp2.get(m)>score))dp2.set(m,score);
        if(!m)break;
      }
    }
    dp=dp2;
  }
  return Math.min(...dp.values());
}
function gen(seed) {
  let x=seed>>>0;
  return n=>{x^=x<<13;x^=x>>>17;x^=x<<5;return (x>>>0)%n};
}
const stories=[
 {name:"minimum-counterexample",sizes:[6,4,4],trace:[0,1,2,0,1,2],budgets:[8]},
 {name:"periodic-wide-conflicts",sizes:[12,4,4,3,8,2],trace:Array.from({length:120},(_,i)=>[0,1,2,0,1,2,3,4,5,4,3,0][i%12]),budgets:[8,12,16,20]},
];
for(let k=1;k<=12;k++){
  const r=gen(k*0x79253), eq=k%4===0;
  const sizes=Array.from({length:9},(_,i)=>eq?4:(1+r(10)));
  const trace=Array.from({length:180},(_,i)=>{
    const regime=(Math.floor(i/20)+k)%3;
    return (r(100)<68?regime*3+r(3):r(9));
  });
  stories.push({name:"phase-"+k,sizes,trace,budgets:[8,14,24]});
}
// Sealed later cases intentionally use a different generator and locality
// mechanism. No policy constants are fitted to these cases.
for(let k=0;k<24;k++){
  const r=gen((k+272)*0x107f6d);
  const sizes=Array.from({length:9},(_,i)=>k%6===0?4:(i<3?9+r(14):1+r(8)));
  const trace=Array.from({length:260},(_,i)=>{
    if(k%3===0)return r(9);
    if(k%3===1)return r(100)<50?r(3):3+r(6);
    return (Math.floor(i/17)+r(Math.floor(i/52)%2?3:6))%9;
  });
  stories.push({name:"stationary-holdout-"+k,sizes,trace,budgets:[9,17,28]});
}
const report=[];
for (const {name,sizes,trace,budgets} of stories){
  for(const capacity of budgets){
    const far=evaluate(trace,sizes,capacity,"far","reads");
    const scoredReads=evaluate(trace,sizes,capacity,"score","reads");
    const scoredBytes=evaluate(trace,sizes,capacity,"score","bytes");
    const optReads=shortest(trace,sizes,capacity,"reads");
    const optBytes=shortest(trace,sizes,capacity,"bytes");
    for(const x of [far,scoredReads,scoredBytes])
      if(x.misses<optReads||x.missBytes<optBytes)throw Error("invalid lower bound "+name);
    if(sizes.every(x=>x===sizes[0])&&(far.misses!==optReads||far.missBytes!==optBytes))throw Error("fixed-size stock departed from optimum");
    report.push({name,budget:capacity,far,scoredReads,scoredBytes,optReads,optBytes});
  }
}
const summary={
 lanes:report.length,
 stockAboveOptReads:report.filter(x=>x.far.misses>x.optReads).length,
 stockAboveOptBytes:report.filter(x=>x.far.missBytes>x.optBytes).length,
 scoredReadWins:report.filter(x=>x.scoredReads.misses<x.far.misses).length,
 scoredReadLosses:report.filter(x=>x.scoredReads.misses>x.far.misses).length,
 scoredByteWins:report.filter(x=>x.scoredBytes.missBytes<x.far.missBytes).length,
 scoredByteLosses:report.filter(x=>x.scoredBytes.missBytes>x.far.missBytes).length
};
console.log(JSON.stringify({summary,report},null,2));
