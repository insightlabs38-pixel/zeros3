# LR942: decoded residency before structural materialization

[Residency-Aware Rewriting, 2026](https://www.sciencedirect.com/science/article/pii/S0167739X2600422X)
uses an emulated restore cache to account for container retention and
thrash. [Cross-Backup First, October 2026](https://www.mdpi.com/2079-9292/15/20/4712)
explores preferring historical base chunks during ingestion. Those
observations motivate testing base reuse against cache pressure instead
of assuming any repeated access should trigger materialization. Unlike
these papers' interventions, the first ZeroS3 trial would only read
already verified cache entries and would not move archive bytes.

Hosted model: use actual MA3784 object sizes and narrow logical bytes
per read (rounded from median 12-read batches) as constants. Vary 3
artificial repeat orders, 4 FIFO cache budgets, 2 initial states,
5 admission policies. Model the current half-budget eligibility
rule; treat correct already-resident copies as zero additional logical
source bytes. This is 24 scenarios, not measured latency, proportional
costs, a production reuse distribution, or a benchmark of cache locks.

At 16 MiB with 3 initially resident bases, narrow-only sees 34.34 MB
logical demand on the reuse case; consuming already resident bytes
before the narrow path sees 11.34 MB. Opportunistically promoting at
the second touch instead raises the same case to 224.19 MB, evicting
77 bases. A cumulative logical-cost crossover does not promote there.
In the interleaved case, consuming only the existing warm entries lowers
47.69 MB to 43.95 MB. At a zero cache budget warm-first has no modeled
benefit; any lookup overhead is pure cost. Actual dense/warm native
receipt MA3814 remains the decision input. A worthwhile follow-up
would first check cache hit/miss lock cost and avoid touching the
decoded cache entirely when its configured budget is zero.

```javascript
console.log(JSON.stringify((() => {
const MiB=1048576;
// Object size and logical narrow/base demand from MA3784, rounded up per read.
const sources=[
 {whole:2102316,narrow:41341},
 {whole:2296405,narrow:37949},
 {whole:3886080,narrow:113398},
];
const shape={
 reuse:Array.from({length:750},(_,i)=>i%150<115?[0,1,0,0,1][i%5]:16+i%20),
 scan:Array.from({length:750},(_,i)=>i<500?4+i%27:[0,1,2][i%3]),
 interleave:Array.from({length:750},(_,i)=>(i*17+i%7)%37),
};
function simulate(ids,cap,mode,primed){
 const cache=new Map();
 const seen=new Map();
 let stored=0,fetched=0,native=0,hit=0,promote=0,evict=0;
 const get=id=>sources[id%3];
 function admit(id,sz){
  if(cache.has(id)||sz>cap/2)return;
  while(stored+sz>cap&&cache.size){
   const key=cache.keys().next().value;
   stored-=cache.get(key);cache.delete(key);
   evict++;
  }
  cache.set(id,sz);stored+=sz;
 }
 for(const id of primed)admit(id,get(id).whole);
 for(const id of ids){
  const {whole,narrow}=get(id);
  if(mode!=="range"&&cache.has(id)){hit++;continue;}
  const n=(seen.get(id)??0)+1;seen.set(id,n);
  if((mode==="whole" || mode==="cross"&&n*narrow>=whole || mode==="two"&&n>=2)&&whole<=cap/2){
    fetched+=whole;promote++;admit(id,whole);
    // Forget speculative cost after eviction/re-admission; no unbounded debt.
    seen.set(id,0);
  }else if(mode==="whole"){fetched+=whole;}
  else{native++;fetched+=narrow;}
  if(stored>cap)throw Error('over budget');
 }
 return {fetched,hit,native,promote,evict};
}
const rows=[];
for(const [name,trace] of Object.entries(shape)){
 for(const cap of [0,8*MiB,16*MiB,32*MiB])for(const primed of [[],[0,1,2]]){
  const r={name,cap,primed:primed.length};
  for(const mode of ["whole","range","warm","two","cross"])r[mode]=simulate(trace,cap,mode,primed);
  if(r.warm.fetched>r.range.fetched || cap===0 && (r.warm.fetched!==r.range.fetched||r.cross.fetched!==r.range.fetched))throw Error('reference control failed');
  rows.push(r);
 }
}
return rows
})(),null,2))
```
