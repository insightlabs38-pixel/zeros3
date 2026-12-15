// LR917: exact deterministic schedule geometry, not a performance test.
function schedule(rate, windows, service, threshold, recheck) {
 const input=windows.flatMap(([length,r])=>Array(length).fill(r*rate));
 const active=input.length, timeLimit=active+service*3;
 let end=0,published=0,inflight=null, count=0, peak=0,busy=0;
 for(let tick=0;tick<timeLimit;tick++){
   let completed=false;
   if(inflight?.when===tick){
     published=inflight.mark;inflight=null;completed=true;count++;
   }
   const n=input[tick]??0;
   end+=n;
   if(!inflight && end-published>=threshold && (n>0 || (recheck&&completed))){
     inflight={mark:end,when:tick+service};
   }
   peak=Math.max(peak,end-published);
   if(inflight && tick<active)busy++;
 }
 return {commits:count,end,published,suffix:end-published,peak,busyTicks:busy,ticks:active};
}
const scenarios={
 quietDuringBuild:[[4,4],[5,5],[90,0]],
 quietBeforeThreshold:[[3,4],[90,0]],
 gradual:[[125,1],[90,0]],
 heavy:[[45,7],[90,0]],
 densePauses:[[8,7],[11,0],[8,7],[90,0]],
};
const rows=[];
for(const [name,trace] of Object.entries(scenarios)){
 for(const service of [4,12,32]){
  const stock=schedule(1,trace,service,16,false),retry=schedule(1,trace,service,16,true);
  if(retry.suffix>=16 && retry.suffix>stock.suffix)throw new Error("bad quiet outcome");
  if(name==="quietBeforeThreshold"&&JSON.stringify(stock)!==JSON.stringify(retry))throw new Error("below threshold");
  rows.push({name,service,threshold:16,stock,retry});
 }
}
const result={units:"abstract journal units and ticks",rows};

console.log(JSON.stringify(result,null,2));
