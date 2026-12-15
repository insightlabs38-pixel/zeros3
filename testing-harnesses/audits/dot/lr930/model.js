// LR930: abstract slot lifetime model; no Go allocator or elapsed claims.
function schedule(total,depth,workers,owner) {
 let explored=0, error=null, finals=0;const set=new Set();
 function walk(issued, consumed,running,ready,buf,trace){
  const token=JSON.stringify([issued,consumed,running,ready,buf]);
  if(set.has(token))return;set.add(token);explored++;
  if(consumed===total){finals++;return;}
  if(issued<total && issued-consumed<depth){
   for(let w=0;w<workers;w++)if(running[w]===null){
    let n=running.slice();n[w]=issued;
    walk(issued+1,consumed,n,ready,buf,[...trace,["issue",issued,w]]);
   }
  }
  for(let w=0;w<workers;w++)if(running[w]!==null){
   let n=running.slice(),r=ready.slice(),b={...buf},i=n[w];n[w]=null;
   let k=owner==="slot"?i%depth:w;
   r[i]=k;b[k]=i;
   walk(issued,consumed,n,r,b,[...trace,["finish",i,w,k]]);
  }
  if(ready[consumed]!=null){
   let k=ready[consumed],r=ready.slice();
   if(buf[k]!==consumed){
    if(error===null)error={expected:consumed,actual:buf[k],trace};return;
   }
   r[consumed]=null;
   walk(issued,consumed+1,running,r,buf,[...trace,["consume",consumed,k]]);
  }
 }
 walk(0,0,Array(workers).fill(null),[],{},[]);return {total,depth,workers,owner,explored,finals,error};
}
const schedules=[];
for(const depth of [1,2,3,4,8])for(const workers of [1,2])for(const owner of ["slot","worker"]){
 const r=schedule(8,depth,workers,owner);if(owner==="slot"&&(r.error||r.finals===0))throw Error("slot safety");schedules.push(r);
}
function spend(rows,depth,limit){
  let incumbent=0, candidate=0, retained=0, maxRetained=0;
  const caps=Array.from({length:depth},()=>[0,0]);
  for(let i=0;i<rows.length;i++){
   const a=caps[i%depth];
   for(let j=0;j<2;j++){
    const bytes=rows[i][j];incumbent+=bytes;
    if(bytes>a[j]){
     const newCap=2**Math.ceil(Math.log2(bytes));candidate+=newCap;
     retained-=a[j];a[j]=newCap<=limit?newCap:0;retained+=a[j];
    }
   }
   maxRetained=Math.max(maxRetained,retained);
  }
  return {records:rows.length,depth,nominalFreshBytes:incumbent,reusePower2Bytes:candidate,maxRetainedBytes:maxRetained};
}
const pricing=[];
for(const n of [4,16,64,256])for(const shape of ["uniform-raw","mixed-raw","compressed","spiky"]){
 let rows=[];
 for(let i=0;i<n;i++){
  let logical=shape==="uniform-raw"?65536:shape==="spiky"&&i%7===0?260000:16384+((i*99991+7181)%100000);
  rows.push(shape==="compressed"?[Math.round(logical*0.34)+64,logical]:[logical+64,0]);
 }
 pricing.push({shape,...spend(rows,8,524288)});
}
const result={schedules,pricing};
if(typeof text==="function")text({states:schedules.reduce((n,r)=>n+r.explored,0),badWorkers:schedules.filter(r=>r.owner==="worker"&&r.error).length,safeSlots:schedules.filter(r=>r.owner==="slot"&&!r.error).length,pricing});else console.log(JSON.stringify(result,null,2));
