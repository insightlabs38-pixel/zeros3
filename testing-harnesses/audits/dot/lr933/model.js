// LR933: nominal selector metadata, not Go memory or elapsed time.
const result=[];
for(const n of [1024,65536,400000]){
 const shapes={
   prefix:i=>i<n/4,
   "rollback-two-runs":i=>i<n/5||(i>=n/2&&i<n*.7),
   sparse:i=>i%127===0,
   alternating:i=>i%2===0,
   "mostly-selected":i=>i%37!==0,
   empty:i=>false
 };
 for(const [shape,pred] of Object.entries(shapes)){
  let pointers=[],runs=[],words=new Uint32Array(Math.ceil(n/32));
  for(let i=0;i<n;i++)if(pred(i)){
   pointers.push(i);words[i>>>5]|=1<<(i&31);
   if(runs.length&&runs[runs.length-1][1]===i)runs[runs.length-1][1]++;
   else runs.push([i,i+1]);
  }
  let cursor=0;for(const [start,end] of runs)for(let i=start;i<end;i++){if(pointers[cursor++]!==i)throw Error("runs not exact");}
  if(cursor!==pointers.length)throw Error("run size");
  cursor=0;for(let i=0;i<n;i++)if((words[i>>>5]>>>(i&31))&1){if(pointers[cursor++]!==i)throw Error("mask not exact");}
  if(cursor!==pointers.length)throw Error("mask size");
  const view=(runs.length===0||runs.length===1&&runs[0][0]===0);
  result.push({rows:n,shape,selected:pointers.length,runs:runs.length,copyWholePtrBytes:8*n,copySelectedPtrBytes:8*pointers.length,runBytes:8*runs.length,bitmapBytes:words.byteLength,borrowablePrefix:view});
 }
}
if(typeof text==="function")text(result.filter(r=>r.rows===400000));else console.log(JSON.stringify(result,null,2));
