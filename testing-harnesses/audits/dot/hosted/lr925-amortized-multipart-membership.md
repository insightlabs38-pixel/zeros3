# LR925: a derived index must earn back cold build and mutations

[Quake, OSDI 2025](https://www.usenix.org/system/files/osdi25-mohoney.pdf)
explicitly uses accesses and update behavior to price adaptive
maintenance, although it indexes vectors rather than metadata.
[LIT, VLDB Journal 2026](https://link.springer.com/article/10.1007/s00778-026-00968-6)
separates current from retained state. Our count must reflect only
active multipart IDs, never historical completed/aborted rows.
[Practical Index Tuning, SIGMOD 2026](https://www.microsoft.com/en-us/research/publication/understanding-and-detecting-query-performance-regression-in-practical-index-tuning/)
documents failures of estimated costs; use a native load control
rather than promoting the following simulation.

MA3510 measured 0.956 ms median locked scan at 65,536 unrelated
multipart rows. Price only this component. The explicit sensitivity
builds cost 1x, 2x, or 4x that scan; mutation and positive lookup
costs are hypothetical, not results. One qualifying negative can
never benefit from building on that first request. At a 2x build
and 100 hypothetical updates between each qualifying deletion, the
first-demand policy is 0.76x direct-scan cost over four requests;
waiting until the second is ~1.00x. At 10,000 hypothetical updates,
even first-demand is 1.22x at four requests, despite a large roster.
The long 16-deletion trace recovers the cold cost in both cases.

Keep the distinction between one-off deletion batches and steady
cleanup; a hard roster-size threshold alone is not a guarantee.
Benchmark MA3516 cold/follow-on deletes and separately price native
mutation overhead before considering a default. Avoid building on
an ordinary nonempty refusal; keep checkpoint/replay semantics
unchanged. No recommendation for an unmeasured production workload.

Reproduce:
```js
function model({
  epochs=[1,2,4,16],
  scan=0.956,        // measured MA3510 median wide locked scan, milliseconds
  buildFactors=[1,2,4],
  changesBetween=[100,10000],
  update=0.00006,   // sensitivity input, not measured
  lookup=0.0002     // sensitivity input, not measured
}={}) {
  const result=[];
  for(const factor of buildFactors) for(const k of changesBetween) for(const reads of epochs) {
    const costs={stock:reads*scan,eager:factor*scan+reads*(k*update+lookup)};
    for(const [name,n] of [["first",1],["second",2]]) {
      const warm=Math.max(0,reads-n);
      costs[name]=Math.min(n,reads)*scan+(reads>=n?factor*scan+warm*(k*update+lookup):0);
    }
    for(const n of [1,2]) {
      const name=n===1?"first":"second";
      if(reads===n && costs[name]<=costs.stock) throw Error("construction did not cost extra");
    }
    result.push({factor,changesPerRead:k,reads,normalized:Object.fromEntries(Object.entries(costs).map(([x,y])=>[x,Math.round(1000*y/costs.stock)/1000]))});
  }
  return result;
}
console.log(model());
```
