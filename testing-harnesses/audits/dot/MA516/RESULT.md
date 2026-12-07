# MA516 complete: profile the residual, not the pre-patch bottleneck

6,144 exact real native 4 KiB reads on selected MA511, four CPU samples confined to the measured operation, and per-profile allocation baseline subtraction after construction. The higher sampling rate perturbs timings; CPU figures are workload accounting within the profiles, not comparative performance claims. Use positive process counters and sampled stack shares rather than deriving utilization from the elapsed field in pprof.

| Exact lane | Allocated B per read | Notable sampled cost |
|---|---:|---|
| HAR16 plain | 147,401 | value collection 55.1% of sampled bytes cumulative; record append 34.6% flat |
| HAR128 Zstd modeled | 563,900 | frame replay 51.9% cumulative, match model 23.2% flat, bufio reader 11.6% flat |
| HAR128 Zstd unaffected | 406,304 | recipe parse 35.0% cumulative, bufio reader 16.1% flat |
| HAR561 plain | 701,640 | recipe parse 74.1% cumulative of bytes, 46.3% sampled CPU |

This motivates a bounded fixed-value allocation experiment for narrow plain reads, and a separate scoped audit of Zstd frame-buffer and wide parser costs. Do not generalize the narrow value finding to wide recipes; the hot paths differ. There is no source change in this batch. See the saved CPU/space/object totals, source/representation/offset pins and runner.
