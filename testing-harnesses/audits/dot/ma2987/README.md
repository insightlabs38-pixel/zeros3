# MA2987 · Wide and snapshot-light DF93 holdouts

Paired signed query comparison on two fresh native stores:
12,000 current roots and no snapshots; 20,000 current roots
and eight snapshots. The wide query names real chunks of a
3 MiB object. Six paired rounds per cell, stock, compact ordinal
roster and an A/A arm. Exact response equality across 72
timed signed queries plus the varied-layout/damage oracle.

| Case | Allocation ratio shared / wide | CPU ratio shared / wide | A/A CPU shared / wide |
|---|---:|---:|---:|
| 12k, no snapshots | 0.923× / 0.923× | 1.053× / 0.912× | 0.931× / 0.907× |
| 20k, eight snapshots | 0.252× / 0.241× | 0.538× / 0.524× | 1.049× / 0.910× |

Allocation was lower every pair. On 20k wide, median allocated
bytes were 74.19→17.86 MB, CPU and elapsed lower in 5/6;
the shared query with 5,800 roots improved all six. At 12k
without snapshots timing is not distinguishable enough from
the A/A variation to promise a speedup. The large-image
combination gate passed. Do not apply these ratios to GET,
ordinary no-history workloads or physical storage.
