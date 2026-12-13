# DF87 verification, second audit pass

Exact source for this pass: active DF87 checkpoint cbc3466097ca86c7c0b1ba9d7381d576886483a5, engine bd00a1b7e54c63f347d2d1427cdc979eb1b2876b. The owner added epoch-based join of prefetched fills. The tested work below lives only on audit/dot. Re-check on the final integration tip before reuse.

## Selective candidates

- **Warm reservations:** [MA2483](ma2483/README.md) applies only when prefetch owns no pages. Cold reads and their epoch joins remain untouched. On the warm method, 4,096 invocations used 131 KB/4,096 allocations instead of 590 KB/8,192; full native fixture retained all 36 GETs and exact reports. It is a CPU/allocation microarchitecture change, not a reduction in full-run network requests.
- **Retained manifest verdicts:** [MA2481](ma2481/README.md) dropped valid single-chunk/equivalent-digest and empty verdicts after their last root merged, not their existing proof checks. 32,768-small-root boundary live heap was 39.23→25.16 MB after GC, and 16,384-distinct-small-root 21.81→14.78 MB. The multi-chunk control retained all 96 and did not regress materially. [MA2484](ma2484/README.md) is standalone validation and [MA2485](ma2485/README.md) is the separate history/snapshot holdout.
- **Planner:** MA2478 reproduced the active source and statically reapplied all four earlier independent diffs. [MA2486](ma2486/README.md) combines the typed heap/flat groups plus the two above and passed nine focused and three race checks, not evidence of additive timing.

## Not defaults

Wide-bundle window alignment consistently saved two requests in the actual 4 MiB window at high cache, but did not activate for default bundle sizes and showed no loopback timing win. Cache budget splits need overlap-heavy holdouts: equal configured allowances do not prove equal RSS. Synthesized prefix shifts demonstrated schedule alignment, not a general released-corpus benefit. The compressed-reader scratch was below 0.4% whole allocation on the tested native stores. Preserve experiments, don't apply them by default.

**DF87 READY:** MA2495 verified that the frozen DF87 code and entire root source set are exactly the audited cbc3466 tree. This remains independent of DF86 integration; qualify any merged source separately.

**Separate recompressed-input option:** MA2493 passed five focused and two race checks. MA2490's complete curl release pair reduced total Verify allocation from about 129.7 to 119.7 MB after native recompression, with no meaningful change under default raw layout or proof time. This scratch patch is independent of the MA2486 bundle.
