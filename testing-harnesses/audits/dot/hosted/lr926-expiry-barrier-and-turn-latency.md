# LR926: fewer maintenance barriers do not imply smaller worst turn

[HATS, FAST 2026](https://www.usenix.org/conference/fast26/presentation/ren)
shows foreground and background interference must be measured
together. [F2FSJ, OSDI 2025](https://www.usenix.org/conference/osdi25/presentation/cui)
separates durability order and checkpoint efficiency; its filesystem
recovery mechanism is not a change to ZeroS3's existing WAL.
[OLTP in the cloud, VLDB Journal 2025](https://link.springer.com/article/10.1007/s00778-025-00913-z)
models group commit as amortizing durable writes rather than eliminating
the wait for an individual transaction.

Apply a deliberately simple sensitivity to the 128-cap automatic
multipart expiry in MA3528. Work is already queued: do not add a
timer to fill each group. Let each append barrier cost S and each
record's prepare/write under the mutation lock cost R. For width W,
total work is ceil(128/W)*S+128*R, but the longest one-commit hold is
S+W*R. A uniformly arriving foreground mutation conditional on that
hold has residual p95 of 95% of hold, before all other queue delays.
No filesystem or native p95 is inferred from the model.

At S=0.30 ms and R=0.01 ms, width 1 to 16 changes modeled
whole-pass time from 39.68 to 3.68 ms, while that single-turn
residual p95 increases from 0.295 to 0.437 ms. At 32 the pass
gets shorter again (2.48 ms), residual rises (0.589 ms).
The width choice needs actual fixed-count signed foreground
writes and documented cancellation granularity, not just barriers
or an injected-sync experiment. V1 and J2 failure recovery also
remain separate validation obligations.

Reproduce:
```js
function model() {
  const out=[];
  for (const syncMs of [.05,.30,1,3]) for(const recordMs of [.005,.01,.025]) {
    for(const width of [1,8,16,32]) {
      const batches=Math.ceil(128/width);
      const totalMs=batches*syncMs+128*recordMs;
      const heldMs=syncMs+recordMs*width;
      out.push({syncMs,recordMs,width,batches,totalMs,heldMs,conditionalResidualP95Ms:.95*heldMs});
    }
  }
  if(out.some(x=>x.batches*x.width!==128 || x.conditionalResidualP95Ms>x.heldMs)) throw Error("invalid batch model");
  return out;
}
console.table(model());
```
