# MA1076: guarded LZ4 trace versus bounded scratch in native archive migration

The page-only 30% allocation reduction in MA1071 shrank to roughly 2% in full native Arrow LZ4_RAW archive migration. Guarded predictor hits occurred on 88 pages per migrate; timings fell within unchanged repeats. A 4,096-entry maximum retained per-compressor sequence buffer avoids an extra decode on predictor misses, but was also within unchanged noise (allocation 0–3% smaller depending on round).

All 12 native runs emitted root `79c06ded…` and the same 60 ordered leaf references, pricing, signed whole/range receipts and deep verification after actual reclaim/repack/reopen. Mixed valid producer sequences (116 pages, eight guarded fallbacks) also kept exact output and recipe identity with both alternatives. At most 2,048 trace entries were retained on that fixture.

Keep both as reusable evidence. Neither qualifies as a whole-migration default; move effort to the reconstruction path where repeated page materialization, not sequence traces, is a larger share.
