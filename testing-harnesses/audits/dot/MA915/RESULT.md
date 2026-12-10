# MA915: warm CAR tail skips work without a directory or retained size
Same DF64+MA907 lazy and allocation-free section width in both arms. 4,704 measured native signed ranges, 42 cells, exact bytes and Content-Range. The jump uses only the regenerated verifier-backed wrapper's payload length; never fast-forwards from an exact exceptional header. Late body/crossing, early body and legacy remain on their existing walk, as proved by equal row counts and zero jumps. Index/padding-only ranges on the valid wrappers jump over the whole payload on every request.

| Warm lane | Paired CPU ratio | CPU wins / 7 |
|----|----:|----:|
| curl 8.15.0-derived index only | .860 | 7 |
| nginx 1.28.0-derived index only | .774 | 5 |
| wide synthetic derived index only | .738 | 6 |
| stored partial exact index only | .806 | 7 |
| stored partial exact padding only | .809 | 6 |

Allocations are essentially unchanged. This captures much of MA910's independent warm tail effect without adding a sparse directory. Do not claim better cold or late-body work; tested cold index was .993 for curl but 1.116 for nginx with unchanged index rebuilds, and some unchanged body/crossing controls were noisy (up to 1.103 measured median). Preserve the exact path; a clean qualifier must be kept separate and remain a candidate for warm-tail-heavy workloads, not a broad default recommendation. Inputs are two fresh release archives cut into valid generated CAR sections and an independent stored partial-index control.
