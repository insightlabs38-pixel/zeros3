# MA1530: sort short-circuit and one slab for offload groups

Extracted the exact DF71/72 grouping function and row layout into a
minimal Go package. Tested the two changes separately: short-circuit
cohort/time/ID decisions, then one backing slab with isolated slices
for final groups. Singletons still appear at precisely the original
positions, including those emitted while a smaller bundle is open.
All 120 input cases matched both alternatives exactly, including no
alias with input; n=0, same timestamps, no bundling and mixed small
and large packs. No engine patch is qualified by these results.

16,384 candidate rows: complete sort/group median wall down 30–41%;
one-cohort allocation 8.39 MB → 2.64 MB, and mixed 6.69 → 3.13 MB.
All-standalone allocation count drops 16,403 → 20 with the same 4.36 MB.
At 64 rows the standalone slab allocates 640 extra bytes, while
reducing allocation count 70 → 7. The comparison excludes fixture
generation, reachability, file stat, upload and S3; these are simulated
candidate rows. Carry only promising pieces into a real dry run with
exact groups, accounting and metadata protection receipts.
