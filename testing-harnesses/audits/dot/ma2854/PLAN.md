# MA2854 — Bind persisted pack runs with inventory ordinals

Read-only baseline: `690e79c4d9efcb166cc3f7a03fb5f9cc4a39c1bd`. Use the existing file-key inventory index to address contiguous binding state rather than allocating a heap account and inserting a second numbering-map entry per covered pack. This is runtime-only; there are no on-disk or pack-identity changes.

Compare exact pack order, level bindings, dropped counts, and uncovered file order on 4,096 actual V2 packs with full, sparse, and absent persisted coverage, plus candidates with missing files, stale paths, duplicate inventory keys, and multiple runs. Time interleaved equal-path paired binding against stock with cached identity and fresh identity; charge the dense table even on sparse coverage. A synthetic dense win is not release evidence.
