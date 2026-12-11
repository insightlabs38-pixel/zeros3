# MA1633: grouped digest strings in DF78 multipart assembly

Engine DF77/78 `6f3505b4ce112793e6ea6245bd2485b0f8933416`,
blob `4eda202b6796f965c3d532772ecff10648ae3a61`.
Keep digest spelling, list order, chunk boundaries, hashing and
presence checks unchanged. Compare per-reference allocation with
128-reference string batches for assemblies of at least 4 MiB.

Seven interleaved pairs per lane, 56 signed completions and exact
signed ranges (including reopened cases). Each stored chunk list
and full object digest matches independently ingesting the same
body. Canonical worker, inline, no-prefix and paged reopen tests
also passed.

| Workload | References | Median allocations | Median allocated bytes |
|---|---:|---:|---:|
| Aligned | 2,000 | 7,162 -> 3,182 | 69,245,048 -> 69,063,144 |
| Misaligned | 277 | 1,165 -> 628 | 11,111,680 -> 11,540,392 |
| Zero | 72 | 514 -> 379 | 21,984,176 -> 21,984,496 |
| Small (bypass) | 8 | 179 -> 187 | 813,128 -> 750,352 |

Allocation counts improved, but cumulative allocated bytes
did not improve meaningfully and CPU medians did not improve
in these short tests. Hold the production change. Test whether
actual payload-buffer reuse in the new assembly and prefix
readers addresses the larger cost.
