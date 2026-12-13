function checkWindow(n,width){
 const seen=new Set();let terminals=0, transitions=0;
 function dfs(claimed, consumed, inflight, slots){
  const stamp=[claimed,consumed,inflight,...slots].join(",");
  if(seen.has(stamp))return;
  seen.add(stamp);
  if(consumed===n){
   if(inflight!==0n||slots.some(v=>v!==-1)||claimed!==n)throw Error("not empty");
   terminals++;return;
  }
  let live=0;
  if(claimed<n&&claimed<consumed+width){
   live++;transitions++;dfs(claimed+1,consumed,inflight|(1n<<BigInt(claimed)),slots);
  }
  for(let i=consumed;i<claimed;i++){
   const bit=1n<<BigInt(i);
   if(!(inflight&bit))continue;
   const slot=i%width;
   if(slots[slot]!==-1)throw Error("unconsumed result overwritten");
   const next=slots.slice();next[slot]=i;
   live++;transitions++;dfs(claimed,consumed,inflight^bit,next);
  }
  const s=consumed%width;
  if(slots[s]!==-1){
   if(slots[s]!==consumed)throw Error("consumed stale result");
   const next=slots.slice();next[s]=-1;
   live++;transitions++;dfs(claimed,consumed+1,inflight,next);
  }
  if(!live)throw Error("dead scheduler");
 }
 dfs(0,0,0n,Array(width).fill(-1));
 if(terminals!==1)throw Error("no clean termination");
 return {reads:n,window:width,states:seen.size,transitions,terminals};
}
const records=[];
for(const w of [1,2,3,4,5,6,8])records.push(checkWindow(3*w+3,w));
console.log(JSON.stringify(records,null,2));
