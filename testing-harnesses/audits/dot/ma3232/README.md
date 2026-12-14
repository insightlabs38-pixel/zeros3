# MA3232: Presize split capture only for one bucket

The byte-bounded detached view is unchanged. A one-bucket store knows
an upper bound on its candidate count and can presize the temporary
header slice. Stores with multiple buckets retain the smaller initial
capacity and same membership check. Exact headers, cap refusal and
flat cursor pages matched in normal/race, including sparse targets
with eight times as many unrelated uploads.

Three-run native cold medians, comparing the two split builders:
- 33,678 curl rows: heap allocation 13.38→5.49 MB, held mutex
  interval 10.04→2.27 ms, total 28.46→21.01 ms.
- 9,834 libarchive rows: 4.05→1.97 MB, lock 1.33→0.69 ms,
  total 6.72→5.53 ms.
- Multiple buckets: allocations exactly matched; timings wandered
  despite using the original capacity. No sparse timing claim.

This lowers overhead after moving the build out of the writer lock,
without retaining full uploads. These remain method results, not
foreground latency or production admission evidence. The next
direct emitter and cache baselines remain independent.
