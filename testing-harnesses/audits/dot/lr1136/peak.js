// Byte-accounting scheduler only. Each job writes a verified replacement
// before releasing exactly its own original allocation. No engine I/O.
const assert=require('node:assert/strict');
function peak(order) {
  let initial=0;for(const {old} of order)initial+=old;
  let used=initial, max=initial;
  for(const {old,next} of order){
    assert(Number.isSafeInteger(old)&&Number.isSafeInteger(next)&&old>=0&&next>=0);
    max=Math.max(max,used+next);used+=next-old;
  }
  return {initial,final:used,peak:max,extra:max-initial};
}
function schedule(jobs){
  return [...jobs].sort((a,b)=>{
    const growA=a.next>a.old, growB=b.next>b.old;
    if(growA!==growB)return +growA - +growB;
    return growA?b.old-a.old:a.next-b.next;
  });
}
function enumerate(a,begin=0){
  if(begin===a.length)return peak(a).peak;
  let best=Infinity;
  for(let i=begin;i<a.length;i++){
    [a[begin],a[i]]=[a[i],a[begin]];
    best=Math.min(best,enumerate(a,begin+1));
    [a[begin],a[i]]=[a[i],a[begin]];
  }
  return best;
}
if(require.main===module){
  let seed=0x82df1802;
  const rnd=max=>{seed=(Math.imul(seed,1664525)+1013904223)>>>0;return (seed>>>12)%max;};
  let improvement=0, worst=0;
  for(let i=0;i<3072;i++){
    const rows=Array.from({length:1+rnd(7)},()=>({old:4096*rnd(40),next:4096*rnd(40)}));
    const plan=peak(schedule(rows));
    assert.equal(plan.peak,enumerate([...rows]),JSON.stringify(rows));
    if(plan.peak<peak(rows).peak){improvement++;worst=Math.max(worst,peak(rows).peak-plan.peak);}
  }
  console.log(JSON.stringify({cases:3072,betterThanInputOrder:improvement,maxAvoidedBytes:worst}));
}
module.exports={schedule,peak};
