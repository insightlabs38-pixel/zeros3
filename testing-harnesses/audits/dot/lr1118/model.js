// Deterministic fixed-worker, per-request service model, not a shared-link or WAN prediction.
const n=384,workers=4, group=32, body=6200, big=8640000;
const shapes={
 sparse:i=>i%97===0,
 spread:i=>i%5===0,
 clustered:i=>i<=76
};
function dataset(absent){
 return Array.from({length:n},(_,i)=>({id:i+1,missing:absent(i+1),size:i+1===201?big:body}));
}
function schedule(data,rtt,method){
 const cost=n=>rtt+n/100000; // 100 MB/s *per issuing worker*.
 const point=d=>({dur:cost(d.missing?0:d.size),ids:[d.id],next:[]});
 const tasks=method==="stock"?data.map(point):[];
 if(method!=="stock")for(let i=0;i<n;i+=group){
  const xs=data.slice(i,i+group), candidates=xs.filter(x=>!x.missing&&x.size<=8*1048576);
  const rejected=xs.filter(x=>x.missing||x.size>8*1048576);
  const dur=cost(candidates.reduce((s,d)=>s+d.size,0));
  if(method==="hold"){
   const next=rejected.map(point);
   // Keeping ownership delays unrelated unissued batches on this worker.
   tasks.push({dur,ids:candidates.map(x=>x.id),next,block:true});
  }else tasks.push({dur,ids:candidates.map(x=>x.id),next:rejected.map(point),block:false});
 }
 let ready=tasks.slice(), active=[], completed=new Map(), t=0;
 const issue=(task,now)=>active.push([now+task.dur,task]);
 while(ready.length||active.length){
  while(active.length<workers&&ready.length)issue(ready.shift(),t);
  active.sort((a,b)=>a[0]-b[0]);
  let x; [t,x]=active.shift();
  for(const id of x.ids)completed.set(id,t);
  if(x.next.length){
   if(x.block){
    const [a,...rest]=x.next;
    issue({...a,next:rest,block:true},t);
   }else ready.push(...x.next);
  }
 }
 if(completed.size!==n)throw Error("lost ownership");
 const times=[...completed.values()].sort((a,b)=>a-b);
 return {p95:Math.round(times[Math.ceil(n*.95)-1]),last:Math.round(times.at(-1))};
}
const rows=[];
for(const [shape,f] of Object.entries(shapes))for(const rtt of [1,10,30]){
 const d=dataset(f);
 rows.push({shape,rtt,...Object.fromEntries(["stock","hold","release"].map(mode=>[mode,schedule(d,rtt,mode)]))});
}
console.log(JSON.stringify(rows,null,2));
