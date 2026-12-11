# MA1683 | Re-test dry GC allocation on current DF77/78

Reapply the old DF73/74 MA1631 path-retention idea to `6f3505b4ce112793e6ea6245bd2485b0f8933416`. Dry GC still walks both trees, reads their file metadata and returns the same reachability and reclaim report; it need not retain eventual deletion path lists. Apply takes the original path and deletion order.

| Owned scratch fixture | Stock → unretained dry allocated B | Median CPU |
|---|---:|---:|
| 2,048 unreferenced chunks + 512 manifests | 3,200,992 → 3,073,432 | 10.64 → 10.51 ms |
| 10,240 unreferenced chunks + 2,560 manifests | 15,578,880 → 14,811,072 | 64.24 → 58.12 ms |

Both sizes returned exact reports in all 28 dry comparisons, with 30 independent signed survivor receipts before/after verified scratch apply. Allocated bytes improve 4–5%; the small CPU control was flat and warm wall should not be generalized. No deletion or format change. MA1684 prices leaf path construction independently; MA1685 qualifies only the small retention change.
