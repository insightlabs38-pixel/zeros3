# LR920: fast-forward replay without hiding multipart state

Primary reads: [F2FSJ, OSDI 2025](https://www.usenix.org/system/files/osdi25-cui.pdf),
[XLL, NSDI 2026](https://www.usenix.org/system/files/nsdi26-shawger.pdf),
and [LogDrive, OSDI 2026](https://www.usenix.org/system/files/osdi26-vickers.pdf).
F2FSJ shifts some repeated metadata writes out of journal apply; its
crash recovery still applies updates in order when there is no live
metadata. XLL separates durable apply boundaries across two layers.
LogDrive's tail protocol illustrates why a durable prefix and the
currently observable prefix cannot be conflated. Their speedups
are not predictions for ZeroS3.

On DF104/105, applyRecord creates the upload entry, validates upload
parts, rejects an abort of an unknown upload, and applies an object
root on completion. An abort is not generically a replay no-op.
I priced only adjacent decoded create/abort of the same ID, absent in
the pre-pair state, against each prefix, with separate observe and
malformed barriers. The model leaves the consumed cursor unchanged.
Guarded mode matched all 444444 prefix/initial-state
checks, and skipped two state updates per canceled pair in 9040
checks. Naive cancellation differed in 9196. For example,
a prior create of the same ID survives an incorrectly elided pair.

Keep the production path unchanged. A cheap pair check still needs
both decoded frames, cannot skip CRC/sequence/cursor handling, and has
no measured workload frequency outside the stress fixture. Current
checkpoint debt patches address the larger replay span. This finite
model is not a Go recovery test or proof about journal I/O.

Reproduce with Node (or any JS console) by running the block:

```javascript
function run(){
 const ops=['CA','CB','AA','AB','UA','UB','FA','FB','S','X'];
 let prefixes=0,coalesced=0,differences=0,naive=0,example=null;
 function apply(a,mode,init){
   const s=init.slice(),out=[],obs=[];let applied=0,last=0;
   for(let i=0;i<a.length;i++){
     const [o,k]=a[i],j=k==='A'?0:1;
     if(o==='X')return [s,out,obs,[i,'malformed'],applied,last];
     if(o==='S'){obs.push(s.join(','));last=i+1;continue}
     if(mode&&o==='C'&&a[i+1]==='A'+k&&(mode===2||s[j]===-1)){
       last=i+2;i++;continue
     }
     if(o==='C')s[j]=0;
     else if(s[j]===-1)return [s,out,obs,[i,'missing'],applied,last];
     else if(o==='U')s[j]++;
     else {if(o==='F')out.push([j,s[j]]);s[j]=-1}
     applied++;last=i+1;
   }
   return [s,out,obs,null,applied,last]
 }
 const eq=(a,b)=>JSON.stringify([...a.slice(0,4),a[5]])===JSON.stringify([...b.slice(0,4),b[5]]);
 function test(a){
   for(const init of [[-1,-1],[1,-1],[-1,2],[1,2]]){
     const p=apply(a,0,init),q=apply(a,1,init),r=apply(a,2,init);prefixes++;
     if(!eq(p,q))differences++;if(q[4]<p[4])coalesced++;
     if(!eq(p,r)){naive++;example??={steps:a,init,before:p.slice(0,4),after:r.slice(0,4)}}
   }
 }
 function visit(a){test(a);if(a.length<5)for(const op of ops)visit([...a,op]);}
 visit([]);
 return {prefixes,coalesced,differences,naive,example};
}

console.log(JSON.stringify(run(),null,2));
```
