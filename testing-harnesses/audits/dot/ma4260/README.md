# MA4260: guarded read-once sealed raw pack sampling

Standalone from exact DF110/111 owner aad58753 / engine f5d66b7c.
Normal/race both matched stock record selection and exact float bits,
read counts, budgets and errors over 20 geometries each, with 640/320
timed arms respectively. Stock policy regression controls, pristine
producer identity, patch forward/inverse and both Linux builds pass.

Holds 32,768 or 65,536 raw entries at 25–100% liveness, two ext4
page states, two budgets, two independently pinned payload families
(Go source and Arrow Brotli Parquet), four alternating ordinary pairs.
Allocation fell 36.8–91.7% across 80 cells. Elapsed medians fell in
76/80 cells and 273/320 individual pairs; the four subgroup median
ratios were 0.856–0.890, but one warm source cell was 1.320×.
See paired.log for all pairs summarized without posthoc exclusion.

New path remains limited to sealed, all-raw 32k–65k packs with at
least quarter live, using immutable record positions and fallback on
unexpected geometry. No whole-store speed claim or default change
on the owner branch; qualify weighted full repack before promotion.
