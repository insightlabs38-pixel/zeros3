console.log(JSON.stringify((()=>{
const rows=[], block=32768, count=128, size=count*block;
for(const [name,trace] of Object.entries({
 single:[14], tightlyClustered:Array.from({length:128},(_,i)=>i%4),
 rotating32:Array.from({length:128},(_,i)=>i%32),
 onePerExtent:Array.from({length:128},(_,i)=>(i*37)%128),
 scatteredReplay:Array.from({length:128},(_,i)=>(i*37)%61),
})){
 for(const refill of [1,2,4])for(const cap of [0,8,16,32])for(const den of [0,16,4]){
  const lru=new Map();let narrow=0,full=false;
  let sum=0;for(const id of trace){
   sum+=id;
   if(full)continue;
   const group=Math.floor(id/refill);
   if(lru.has(group)){lru.delete(group);lru.set(group,true);continue;}
   if(den&&narrow>=size/den){full=true;continue;}
   narrow+=block*refill;
   if(cap){lru.set(group,true);if(lru.size>cap)lru.delete(lru.keys().next().value);}
  }
  if(sum!==trace.reduce((x,y)=>x+y,0))throw Error("request count changed");
  rows.push({name,refill,cap,den,narrow,full,fetch:narrow+(full?size:0)});
 }
}
return rows;
})(),null,2))
