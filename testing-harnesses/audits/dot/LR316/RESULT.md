# LR316: native prefetch did not change the layout verdict

**Verdict: NEGATIVE_WITH_EVIDENCE.** Repeat the same production current releases and 576 checked 4 KiB ranges as LR315 with default read-ahead enabled. Wait for actual pending reservation completion. Prefetch took 4–91 page fills per cell, but by the end the exact multisets of per-object page-coordinate/width sets matched the demand-only run in all six cells (ignore generated cache file names). Final physical bytes and backend range bytes also matched in every native cell.

All 2,260 replay page checks succeeded at identical costs to LR315: −5.90% in curl scatter, −1.92% in jq, −0.87% in nginx, and no savings in any clustered case for 256-page stripes. Two explicit calls per operation remained. The 10% threshold was not met for any qualified real-shape cell. Keep the native cache format; the synthetic positive cases define a possible future workload, not a storage win on this release corpus.
