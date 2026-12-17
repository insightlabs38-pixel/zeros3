// LR1208: queue grouping and completion dependency model, not Go runtime timing.
function run(submissions,cap,mode,panicSub) {
  const queue=[];
  let signals=0;
  for(let i=0;i<submissions.length;i++){
    const members=submissions[i];
    const direct=i===0;
    for(let j=0;j<members.length;j++){
      const waiter=j===0&&(!direct||mode!==2);
      const done=mode===0||waiter;
      const lead=waiter;
      signals+=+done + +lead;
      queue.push({i,j,done,lead,len:members[j]});
    }
  }
  let first=true;const trace=[];
  while(queue.length){
    if(!first&&!queue[0].lead)throw Error("no baton channel on queued leader");
    first=false;
    let cut=queue.length,total=0;
    for(let i=0;cap>0&&i<queue.length;i++){
      const r=queue[i];
      if(i>0&&r.lead&&total>0){
        let next=0;
        for(let j=i;j<queue.length&&(j===i||!queue[j].lead);j++)next+=queue[j].len;
        if(total+next>cap){cut=i;break}
      }
      total+=r.len;
    }
    const group=queue.splice(0,cut);
    if(queue.length&&queue[0].j!==0)throw Error("cut within a submission");
    const poisoned=group.some(r=>r.i===panicSub);
    const complete=group.filter(r=>r.j===0).map(r=>r.i);
    for(const r of group){
      if(r.j===0&&r.i!==0&&!r.done)throw Error("missing follower completion");
    }
    // Like the Go leader's deferred closure: mark all batch results (or
    // poison) before any completion is observable. Direct leader doesn't
    // need a self-signal to return on its own stack.
    trace.push({members:group.map(r=>[r.i,r.j]),complete,poisoned});
  }
  return {signals,trace};
}
const lens=[[0],[1],[8],[1,0,1],[6,10],[0,0,0],[7,0,1,3]];
let total=0, reduced1=0,reduced2=0;
for(let i=0;i<7;i++)for(let j=0;j<7;j++)for(let k=0;k<7;k++){
 const x=[lens[i],lens[j],lens[k]];
 for(const c of [0,2,7,12,65])for(const p of [-1,0,1,2]){
  const a=run(x,c,0,p),b=run(x,c,1,p),d=run(x,c,2,p);
  if(JSON.stringify(a.trace)!==JSON.stringify(b.trace)||JSON.stringify(a.trace)!==JSON.stringify(d.trace))throw Error("different observable order");
  total++;if(b.signals<a.signals)reduced1++;if(d.signals<a.signals)reduced2++;
 }
}
console.log(JSON.stringify({cases:total,tailOmissionReduces:reduced1,leaderOmissionReduces:reduced2,mismatches:0}));
