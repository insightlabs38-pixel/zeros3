# DF139-I2 follow-up: native numeric price for schema-free mixed records
Exact unmodified DF139 8c8941471b643db3f833a6246fb3f0795041c396 / engine 93e4d6b121baf1c85a95bea369802a5ec3e09c7c. Reuses unit122 actual independently pinned 34/28-byte LiDAR decoded samples. No declared field schema used for inference.

Require agreement of byte-correlation stride estimates in separated source regions. Dynamic program across field widths 1,2,3,4,6,8,12,16,24,32; price two aligned ~64 KiB windows using literal DF139 native pack compressor (numeric+static), adding native record/header/digest allowance. Select fields, raw or simple byte planes on a distinct third validation window with 3% incremental margin and fall back for tiny/unstable geometry. The native physical full-data pack+recipe experiment verifies exact original whole contents and 32 selected ranges. Full-data results include the small training windows; this is a per-input admission policy, not independent training on one object and prediction on another. Actual held-out sections of both original LAZ files are separate input cases.

| Exact decoded sample | Ordinary raw | Declared schema (122) | Native-price inferred |
|---|---:|---:|---:|
| Autzen dev | 1,612,280 | 1,001,523 | 820,884 |
| Autzen hold | 1,526,954 | 950,381 | 801,181 |
| libLAS dev | 1,445,603 | 687,174 | 681,641 |
| libLAS hold | 1,391,426 | 757,356 | 745,568 |

Held-out savings 47.5% and 46.4% vs actual native raw. Improved grouping over declared schema lowers Autzen heldout a further 15.7%; libLAS 1.6%. Inferred fields can combine predictor-compatible neighbors rather than duplicate physical schema (e.g. 8/4/3/1/4/8/6 and 4/12/4/8). All four actual large samples admitted. Small controls rejected without encoding, actual compressed wheel/source text and uniform random rejected on unstable stride, actual ERSST homogeneous array rejected by 3% validation margin (full alternative only 2.56% smaller, 4x encoding CPU and ~3x selected range CPU in this run). Numeric-price inference costs 0.93–1.61s CPU per large sample, followed by ~0.96–1.18s native encode, versus raw native encode 0.37–0.52s. Larger 4 KiB range encoded-byte charges drop ~50% but CPU varies; do not claim uniform latency improvement.

Resolution: serious representation candidate, not production-ready. This is a distinct mechanism from codec11 alone: field regrouping makes native numeric coding substantially more effective even without external schema. Need compact bounded self-contained record serialization (or existing structured representation), whole-object vs per-chunk admission CPU amortization, diverse row geometry and format/recovery/feature qualification. This independent exact prototype is retained; no new public codec or default yet. No cumulative work.
