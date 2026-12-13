# MA2757: exact membership projections

Owner blob `fdb3c553890488ad1c9da2f38c94a96513e60944`.
The engine currently copies two maps under the record-index read
lock; inventory needs a sorted list and regroup needs only a mask
for the actual legacy files. These experiments are independently
switched; no on-disk change.

- Inventory-only: 12 native listings used 54% less allocation
  in pure groups and 52% less with stale, tomb, and fresh legacy
  files. Median paired wall ratios 0.554 and 0.644, each 4/4.
- Regroup-only: complete native regroup used ~99.93% less
  allocation without legacy records (2.71 MB→1.94 KB) and
  59% less in the mixed case. Median paired elapsed ratios
  0.022 and 0.500, each 4/4. The later compaction refresh stays.
- All 48 arms returned the same sorted live inventory, exact
  reopened records, report and group-file bytes for their shape.
  The 4,352-file large-legacy control preserved exactness and
  allocation. It had concurrent host work and very noisy wall
  ratios, including on unchanged code; no timing claim there.

The plans are independent. Keep them separate pending focused
race/build and a concurrent inventory/publisher holdout. Do not
infer production GC speed from a deliberately empty-regroup call.
