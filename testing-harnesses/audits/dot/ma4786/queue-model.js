const result=(() => {
"use strict";
const widths=[1,2,3,4], caps=[0,1,2,4,8];
const seqs=(n)=>{
 if(!n)return [[]];
 return seqs(n-1).flatMap(r=>[0,1,3].map(v=>[v,...r]));
};
function cut(q,cap) {
 if(cap<=0)return q.length;
 let total=0;
 for(let i=0;i<q.length;i++){
  if(i>0&&q[i].first&&total>0){
   let b=0,j=i;
   do {b+=q[j].bytes;++j;} while(j<q.length&&!q[j].first);
   if(total+b>cap)return i;
  }
  total+=q[i].bytes;
 }
 return q.length;
}
let cases=0,groups=0,extra=0,errChecks=0;
for(const a of widths)for(const b of widths)for(const c of widths){
 const n=a+b+c;
 // Keep the exhaustive table short; use every nonnegative row shape
 // up to seven members plus a deterministic width-only large check.
 if(n>7)continue;
 for(const setup of seqs(n))for(const cap of caps)for(const fail of [false,true]){
  let q=setup.map((bytes,i)=>({i,bytes,first:i===0||i===a||i===a+b}));
  let old=[],cand=[],written=new Map();
  while(q.length){
   const k=cut(q,cap);
   if(k<=0||k>q.length||(k<q.length&&!q[k].first))throw Error("group split a submission");
   const batch=q.slice(0,k);q=q.slice(k);
   // A model of leader completion after all outcome fields are assigned.
   for(const x of batch)written.set(x.i,fail?"same failure":x.i);
   for(const x of batch){
    if(x.first){
     const end=batch.find(y=>y.i>x.i&&y.first)?.i??batch[batch.length-1].i+1;
     for(let i=x.i;i<end;i++){
      if(!written.has(i))throw Error("observable early wake");
      errChecks++;
     }
     old.push(x.i);cand.push(x.i);
    }else extra++;
   }
   groups++;
  }
  if(old.join(",")!==cand.join(",")||old.join(",")!==[0,a,a+b].join(","))throw Error("waiter order");
  cases++;
 }
}
const big=Array.from({length:1000},(_,i)=>({i,bytes:1,first:i===0}));
if(cut(big,1)!==1000)throw Error("oversized first submission split");
return {cases,groups,completionChecks:errChecks,secondaryNotificationsNotObserved:extra,oversizedFirstSubmission:1000};
})();
console.log(JSON.stringify(result,null,2));
