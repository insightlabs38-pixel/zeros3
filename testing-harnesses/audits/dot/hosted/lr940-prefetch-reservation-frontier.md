# LR940: oversubscribed ZeroS3 remote prefetch plans

Pinned read-only engine DF108/109 `a3312015460ea99e451a681aafd875b38edab760`, Go blob
`e2c932bf3eee8a0f2dc6aff50bfde26d0fc24d47`. In `remoteStore.prefetch`, byte
ranges merge first at the link-derived gap (fallback 256 KiB), then the plan
reserves pages against half the remote cache. A failed reservation returns
rather than splitting. At the default 64 MiB cache, a single merged span
over 32 MiB cannot be prefetched even if the budget is entirely free.

- [WaRP, Oct 2026](https://arxiv.org/html/2610.29689v1), sections 3-4 and 6-7:
  jointly account for aggregate read work and dominant GET at finite parallelism.
  Lance/vector numbers do not transfer; ZeroS3 uses asynchronous soft prefetch, not a hard query GET limit.
- [Polars, Dec 2026](https://pola.rs/posts/fast-object-store-reads/): fill
  available network capacity while keeping explicit backpressure against excess
  staging and distinguishing concurrency from rate. Its published cloud scan
  measurements do not establish a choice for ZeroS3's opportunistic read-ahead.
- [RASK, FAST 2026](https://www.usenix.org/system/files/fast26-zhao.pdf):
  a compact range-aware index and coalescing at the block metadata level, useful
  for reasoning about provenance boundaries, not evidence for earlier remote GETs.

The hosted JS model below completed 63 synthetic combinations. It models only initial
prefetch admission with zero concurrent completion, cold page-aligned single-object
input, never authenticated bytes or server latency. Stock and two alternates
agree exactly whenever the stock plan entirely fits. At cap 2048 pages and
gap 16, stock admits 0 pages for a 128 MiB span or 16 chained near-spans;
prefix planning admits 2048 needed pages for both. For a 4096-page interval
followed by eight scattered pages, prefix admits 2048 pages but does not reach
the small pages. The fair lane admits 512 plus all eight, using only 520 pages.
Neither policy dominates. The independent exhaustive small-plan oracle at
the small cluster chooses 1, 3 and 4 GETs at parallelism 1, 4 and 8 under the
same GET limit of 16, rather than treating the fixed gap as universally best.

Do not change defaults from this model. Price stock, bounded initial prefix,
and a bounded sparse/control lane with actual signed bytes, origin GET and
wire counts, foreground order (not solely physical sort), oversubscribed
and prewarmed cache readings, and actual close/in-flight overlap. Leave
record verification, background budgets, and error paths unchanged.
Reproduce by running the expression below in Node or a hosted JS runtime.

```javascript
console.log(JSON.stringify((() => {
 const page=16*1024;
 const demand=rs=>rs.reduce((s,r)=>s+r[1]-r[0],0);
 function merge(rs,gap,max=Infinity){const out=[];for(const [a,b] of rs){const t=out.at(-1);if(t&&a-t[1]<=gap&&b-t[0]<=max)t[1]=b;else out.push([a,b]);}return out;}
 function stock(rs,gap,cap){const out=[];let free=cap;for(const [a,b] of merge(rs,gap)){if(b-a>free)break;out.push([a,b]);free-=b-a;}return out;}
 function bounded(rs,gap,cap,gran,fair=false){const out=[];let free=cap;
   const old=merge(rs,gap);
   if (demand(old)<=cap)return old;
   for (const [a,b] of merge(rs,gap,gran)){
     if(free===0)break;
     const hi=Math.min(b,a+free,fair?a+gran:Infinity);
     const last=rs.filter(r=>r[0]<hi&&r[1]>a).at(-1);
     if(!last)throw Error('no demand in new span');
     const end=Math.min(hi,last[1]);
     out.push([a,end]);free-=end-a;
   }
   return out;
 }
 function cov(d,p){let num=0;for(const [a,b] of d)for(const [c,e] of p)num+=Math.max(0,Math.min(b,e)-Math.max(a,c));return num;}
 // Exact small-n exhaustive contiguous partition; not an implementation of WaRP.
 function oracle(rs, P, K, cap){
  const tau=len=>2+len*page/128000;let best=null;
  function visit(i,out,read,w,b){
   if(i===rs.length){const t=(w+(P-1)*b)/P; if(!best||t<best.t)best={t,read,k:out};return;}
   if(out===K)return;
   const a=rs[i][0];
   for(let j=i;j<rs.length;j++){const len=rs[j][1]-a;if(read+len>cap)break;const x=tau(len);visit(j+1,out+1,read+len,w+x,Math.max(b,x));}
  }
  visit(0,0,0,0,0);return best;
 }
 const sized=(n,len,gap)=>Array.from({length:n},(_,i)=>[i*(len+gap),i*(len+gap)+len])
 const lanes=[
   ["small-cluster",sized(12,2,1)],
   ["sparse",sized(12,1,80)],
   ["wide-single",[[0,8192]]],
   ["near-giant-prefix",sized(16,255,3)],
   ["large-then-sparse",[[0,4096],...sized(8,1,100).map(([a,b])=>[a+5000,b+5000])]],
   ["two-moderate-runs",[[0,512],[4096,4608]]],
   ["early-dense-late-sparse",[...sized(8,37,3),...sized(8,1,100).map(([a,b])=>[a+1000,b+1000])]],
 ];
 const out=[];
 for (const [name,rs] of lanes) for(const cap of [64,1024,2048])for(const gap of [1,16,64]){
  const gran=Math.max(1,Math.min(cap,512)); const a=stock(rs,gap,cap),b=bounded(rs,gap,cap,gran),f=bounded(rs,gap,cap,gran,true),valid=(p)=>p.every((r,i)=>r[0]<r[1]&&(!i||r[0]>=p[i-1][1]))&&demand(p)<=cap;
  if(!valid(a)||!valid(b)||!valid(f))throw Error('geometry or budget');
  if(demand(merge(rs,gap))<=cap&&(JSON.stringify(a)!==JSON.stringify(b)||JSON.stringify(a)!==JSON.stringify(f)))throw Error('nonsaturating control differs');
  out.push({name,cap,gap,required:demand(rs),stock:[a.length,demand(a),cov(rs,a)],bounded:[b.length,demand(b),cov(rs,b)],fair:[f.length,demand(f),cov(rs,f)]});
 }
 const oracleOut=[];
 for(const [name,rs] of lanes.filter(([,q])=>q.length<=16&&demand(q)<1024)) for (const P of [1,4,8]) for(const K of [2,6,16]){
  oracleOut.push({name,P,K,score:oracle(rs,P,K,1024)});
 }
 return {page,lanes:out,oracle:oracleOut};
})(),null,2))
```
