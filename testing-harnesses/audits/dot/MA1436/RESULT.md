# MA1436: a raw sample is useful for ranking, not a safe capacity bound

Twelve real single-pack rewrites on the pinned release cohorts, with original data, deterministic 25%/50% incompressible substitutions, and actual history prune controls. All produced one measured replacement file and verified with exact retained data. The offline real output was compared with the stock online raw-sample estimate and conservative raw preflight bound; no floor was changed to obtain a result.

Against allocated pack blocks, the sampled estimate ranged from **35.0% below** actual on pruned mixed curl to **61.4% above** on unpruned noisy nginx+jq. The conservative raw bound exceeded actual in every tested shape. On the discrete headroom grid, sample estimates without a variable margin identified 41 feasible shapes/allowances but wrongly passed one (of 46 truly feasible combinations). A 25% margin happened to yield no false passes on this grid but found only 33 feasible combinations; it is not an upper bound and does not cover the worst underprediction in continuous headroom.

This supports keeping a separately enforced exact output cap and an independent capacity reservation. A new approximate preflight is not selected. [Method](METHOD.md), [actual receipts](focused.log), and [shadow grid](summary.log).
