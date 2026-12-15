# LR923: distinguish sparse range starts from frame intersections

Scope: read-only DF104/105, engine 379e2843c58b26c3a97af3799f458a923bb302ab.
The existing LZRC policy scales its sparse decode price by frame span
divided by object size. This is exact for uniform one-byte reads.
Recovery and correctness are unrelated. No threshold or default change.

Recent primary literature motivates separating retained space, read
work and queue occupancy rather than copying their reported gains:
- [PolarStore, FAST 2026](https://www.usenix.org/system/files/fast26-hu.pdf):
  sections 3.2 and 5 separate redo/page-read latency from capacity;
  its hardware architecture is not a ZeroS3 proposal.
- [The Free Lunch Has a Queue, ADMS 2026](https://vldb.org/2026/Workshops/VLDB-Workshops-2026/ADMS/ADMS26_7.pdf):
  batch size and queue state can reverse the best execution path; our
  software-only study must measure signed reads under active encoding.
- [Waiting to Decompress, CIDR 2026](https://vldb.org/cidrdb/papers/2026/p34-kipf.pdf):
  charge future reads and retention independently of encoding work.
  Neither its codecs nor its cloud prices enter this model.

For a frame [a,b), an inclusive start range [0,N-w] intersects it if
the start is in [a-w+1,b-1]. Count that intersection exactly. Checked
all legal starts for four widths on 16 equal frames in a 1 MiB object.
With 4 KiB uniform windows, touch probabilities are 6.27%-6.67%,
close to the 6.25% heuristic. At 64 KiB they are 6.67%-13.33%, and
at 256 KiB 8.33%-41.67%. The explicitly synthetic skewed trace has
one hot frame at 81%-88% depending on width. A synthetic near-margin
panel reverses 8/16 choices at 64 KiB (uniform), but is not a result
on actual compression candidates.

Next test: record aligned and unaligned signed range intersections
and a real archive warm control; charge the recorded widths only
for the same tenant/size stratum, then hold out a second release
family. Count native decode work and logical/physical retained
bytes separately. Do not make a trace-derived model the default
without proving that bursty traffic and changed access drift hold.

Reproduce in JavaScript:
```js
function study() {
  const N=1<<20, W=N/16;
  const result=[];
  function overlaps(j,s,w){return s<((j+1)*W) && (s+w)>j*W;}
  for(const width of [1,4096,65536,262144]){
    const starts=N-width+1;
    const exact=Array.from({length:16},(_,j)=>Math.max(0, Math.min(starts-1,(j+1)*W-1)-Math.max(0,j*W-width+1)+1));
    const swept=new Array(16).fill(0);
    for(let s=0;s<starts;s++){const a=Math.floor(s/W),b=Math.floor((s+width-1)/W);for(let j=a;j<=b;j++)swept[j]++;}
    if (swept.some((x,j)=>x!==exact[j]))throw Error("interval sum mismatch");
    const burst=new Array(16).fill(0); let total=0;
    for(let i=0;i<1024;i++){
      const s=i<820?(i*37)%Math.min(32768,starts):((i-820)*65521)%starts;
      for(let j=0;j<16;j++) if(overlaps(j,s,width))burst[j]++;
      total++;
    }
    const nominal=W/N, uniform=exact.map(x=>x/starts), skew=burst.map(x=>x/total);
    const flips=p=>[...Array(16)].map((_,i)=>i).filter(i=>((i%4+1)*.035>=nominal)!==((i%4+1)*.035>=p[i])).length;
    result.push({width, nominal, uniformMin:Math.min(...uniform),uniformMax:Math.max(...uniform),skewMin:Math.min(...skew),skewMax:Math.max(...skew),uniformFlips:flips(uniform),burstFlips:flips(skew)});
  }
  return result;
}
console.log(study());
```
