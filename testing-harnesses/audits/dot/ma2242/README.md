# MA2242: Batched owner lookups do not earn a planner change
Read-only DF81 engine `35aa81b3156f777d4d929b35fd3ea93998caff60`. Replace scalar
ownership resolution with bounded vector lookup only inside the existing binary
reference walker. Scalar and vector arms use the same metadata-walk strategy on
each fixture. Nine alternated pairs per lane. Actual upstream nginx and zstd TARs
with overlapping slices across current objects and archived versions. Exact dry
reports and ordered pack and metadata identities held in all 36 runs.

| Locator/fixture | Scalar to batched | Median paired wall ratio | Median paired allocation ratio |
|--|--|--:|--:|
| nginx resident | 678 lookups; zero disk rows either arm | 1.091 | 1.000 |
| zstd persisted | 927 lookups; 2,436 disk rows either arm | 0.956 | 0.987 |

The 120 persisted-vector groups did not avoid any rows. They dispatched the same
searches in small per-manifest groups. Each dry run planned 12 cold packs, with no
metadata packs excluded in these inline fixtures. This is not validation of the
exclusion path or a benchmark of large, dispersed persisted runs. No patch selected.
A different experiment could group queries across manifests or prove ownership
directly from ordered on-disk rows; only pursue with meaningful avoided probes.
