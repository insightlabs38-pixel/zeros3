# MA3244: Build the detached upload roster only once

The MA3239 experiment sorted 40-byte rows, then allocated a second
compact array and copied offset metadata into it. Allocate the compact
destination directly from the detached identity snapshot instead.
Use the same backing bytes, sort order, ISO representation,
bounded delta and admission rule. No engine wiring is proposed.

| Release paths | Cold base allocation | Cold base plus 48 churn pages |
| --- | ---: | ---: |
| curl 8.24.0 | 2.517 → 1.140 MB | 4.707 → 1.955 MB |
| libarchive 3.8.9 | 0.775 → 0.471 MB | 1.398 → 0.784 MB |

Three native runs per arm (old, fused, old duplicate). Curl churn
allocations fell by 58% and libarchive by 44%; median elapsed also
fell in both, but slow outliers occurred in both arms. These are
method measurements over real release paths with synthetic uploads,
not HTTP latency, default policy, or a smaller resident cache claim.

Normal and race runs independently matched 720 exact pages, base
arena bytes and bounded overlays. The final cache charge did not
change. Reproduce with `bash ma3244/run.sh`; inputs and prior
qualified lab arms are pinned in the runner. Hold integration until
the signed mixed-load results and eviction economics support it.
