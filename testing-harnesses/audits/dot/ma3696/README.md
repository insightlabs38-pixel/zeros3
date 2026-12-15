# MA3696: a sparse Zstd route can save memory, not reliably time

Price entry only when the rounded sparse head is at most
half the dense head allocation. This fixes MA3678's lack
of exercised scope: 2 of each 10 sampled exact compressed
ranges routed on both real families, all four rounds, with
zero promotions. Original hash width and rank order are
unchanged. Complete state and promotion oracle plus native
read bytes passed ordinary and race.

Cumulative Go allocation over 10 sampled requests: text
366.1–366.2 → 349.4 MB; binary 449.8–449.9 → 433.0 MB.
That is a real 3.7–4.6% reduction on these traces, not the
nominal head-table ratio or resident RSS. Text elapsed
medians 168–179 → 193 ms, binary 335–351 → 352 ms with
wide variation. No speed or default recommendation.
If memory is the goal, price a strictly bounded replay
pool separately and confirm rank position wrap/ownership.
