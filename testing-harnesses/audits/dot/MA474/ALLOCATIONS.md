# MA474: reduce wide recipe allocations without caching

**Promising, not selected.** The native 4 KiB range bench disables the Parquet derived cache on both versions. Pooled medians of six samples across baseline/candidate/candidate/baseline process order:

| Width | Baseline ns/op | Reserved ns/op | Baseline → reserved allocated B/op | Allocations/op |
|---|---:|---:|---:|---:|
| 16 | 37,983 | 38,609 | 37,920 → 37,920 | 243 → 243 |
| 128 | 107,733 | 94,180 | 135,840 → 109,936 | 623 → 608 |
| 1,024 | 701,595 | 463,037 | 894,816 → 678,576 | 3,296 → 3,270 |

At 128 and 1,024 columns this is 19.1% and 24.2% fewer allocated bytes, with the measured narrow allocation unchanged. The timing observations are specific to synthetic wide recipes, not a p95 or wider engine claim. The benchmark also creates a generic cache in its warm-labeled controls, but neither code version retains derived Parquet metadata. Those controls reproduce the allocation counts; some small timings vary.

Persisted native exact 4 KiB range checks (16/128/1,024) and the 11 producer page/whole/range tests passed on both sources. The independent parallel Brotli/LZ4 control initially failed equally on both because the required testdata/p7 symlink was omitted; no such result counts as passed. The fixture link is restored. The control rerun and integrated qualification after MA465-RAW are queued. The actual effect does not depend on repeatedly reading the same file.
