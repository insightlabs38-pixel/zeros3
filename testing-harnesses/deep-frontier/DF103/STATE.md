# DF103 state

- Owner token: df103-394ef86597a4 (DF103 standalone owner and sole publisher to research/next).
- Baseline: research/next 398d6efaff026c4e012070d24b8178ecd721ed5d (DF101_COMPLETE DF102_COMPLETE DF101_DF102_INTEGRATED; tested tree 3d2b48fc; both leases released).
- Lease: active, expires 2026-12-15T05:05:00Z.
- Checkpoint: engine fix authDeltaBody.prefetchFrames visits only prefetchable frames (quadratic scan; StreamingGet_Matrix retire-all 221 -> 4.5 CPU-s); test repairs (DF92 concurrent publish, DF100 writers/cut, bulk proxy, FB10 stale fill) with receipts raw/repairs.txt; same-host A/B panel raw/ab-panel-alone.tsv (base 5e63f63e == current).
- Remaining: slowdown analysis (lane CPU vs host), fixture/runner cost reductions, fast + authority once on the frozen tree, README, DF103_COMPLETE.
