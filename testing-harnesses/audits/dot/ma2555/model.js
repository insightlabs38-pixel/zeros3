function test(schedule,w){
 const n=Math.max(...schedule)+1;
 const uses=Array(n).fill(0);let next=0;
 for(const id of schedule){if(id>next)throw Error("bad first-use order");if(id===next)next++;uses[id]++;}
 const seen=new Set();let terminal=0,steps=0,heldPeak=0;
 function go(claimed,firstUsed,q,inflight,slots,held){
  const state=[claimed,firstUsed,q,inflight,...slots,...held].join(",");
  if(seen.has(state))return;
  seen.add(state);
  heldPeak=Math.max(heldPeak,held.filter(x=>x>0).length);
  if(q===schedule.length){
   if(claimed!==n||firstUsed!==n||inflight!==0n||slots.some(x=>x!==-1)||held.some(x=>x!==0))throw Error("undrained state");
   terminal++;return;
  }
  let advanced=0;
  if(claimed<n&&claimed<firstUsed+w){
   advanced++;steps++;go(claimed+1,firstUsed,q,inflight|(1n<<BigInt(claimed)),slots,held);
  }
  for(let id=firstUsed;id<claimed;id++){
   const bit=1n<<BigInt(id);
   if(!(inflight&bit))continue;
   const slot=id%w;
   if(slots[slot]!==-1)throw Error("slot overwritten");
   const p=slots.slice();p[slot]=id;
   advanced++;steps++;go(claimed,firstUsed,q,inflight^bit,p,held);
  }
  const id=schedule[q];
  if(id===firstUsed){
   const slot=id%w;
   if(slots[slot]!==-1){
    if(slots[slot]!==id)throw Error("stale ready");
    const p=slots.slice();p[slot]=-1;
    const h=held.slice();h[id]=uses[id]-1;
    advanced++;steps++;go(claimed,firstUsed+1,q+1,inflight,p,h);
   }
  }else{
   if(id>firstUsed||held[id]<=0)throw Error("missing retained read");
   const h=held.slice();h[id]--;
   advanced++;steps++;go(claimed,firstUsed,q+1,inflight,slots,h);
  }
  if(!advanced)throw Error("blocked scheduler");
 }
 go(0,0,0,0n,Array(w).fill(-1),Array(n).fill(0));
 if(terminal!==1)throw Error("no clean terminal");
 return {reads:n,refs:schedule.length,w,states:seen.size,steps,heldPeak,terminal};
}
const schedules=[
 [0,1,0,2,3,2,4,5,0,6,5,7,4,8,8],
 [0,1,2,3,4,5,6,7,8,7,5,3,1,8,4,0,2,6],
 [0,0,1,1,2,2,3,3,4,4,5,5,6,6,7,7,8,8],
 [0,1,2,3,4,5,6,7,8],
];
const results=[];
for(const schedule of schedules)for(const w of [1,2,3,4,6])results.push(test(schedule,w));
console.log(JSON.stringify(results,null,2));
