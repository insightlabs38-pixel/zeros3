console.log(JSON.stringify((() => {
 let seed=3824;
 function rng(n){seed=(Math.imul(seed,1664525)+1013904223)>>>0;return seed%n;}
 let windows=65536, probes=0, matches=0, reversals=0, excluded=0;
 for(let w=0;w<windows;w++){
  const start=rng(16384)+(w%97===0?2**31:0), lim=start+1+rng(4096);
  const set=new Set();
  if(w%3!==0)for(let j=0,n=rng(48);j<n;j++)set.add(start-96+rng(lim-start+192));
  const sorted=[...set].sort((a,b)=>a-b);
  let begin=sorted.findIndex(x=>x>=start);if(begin<0)begin=sorted.length;
  const active=begin<sorted.length&&sorted[begin]<lim;
  if(!active)excluded++;
  let cursor=begin,lastSlot=-1;
  for(let i=start;i+3<lim;i+=1+rng(13)){
   if(rng(3)===0)continue;
   const slot=i+rng(Math.min(12,lim-i-3));
   if(slot<lastSlot)reversals++;
   lastSlot=slot;
   const truth=set.has(slot), byWindow=active&&set.has(slot);
   while(cursor<sorted.length&&sorted[cursor]<i)cursor++;
   let byCursor=false;
   if(active)for(let j=cursor;j<sorted.length&&sorted[j]<=slot;j++)if(sorted[j]===slot){byCursor=true;break;}
   if(truth!==byWindow||truth!==byCursor)throw Error('exception mismatch');
   if(truth)matches++;
   probes++;
  }
 }
 return {windows,probes,matches,reversals,excluded};
})()));
