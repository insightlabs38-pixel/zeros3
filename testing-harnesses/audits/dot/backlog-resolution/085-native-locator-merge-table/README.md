# DF63 D63-P: exact locator merge bucket-table construction (held)

Independent native microarchitecture experiment against exact DF135 owner. Current mergeLevels bulk-merges sorted immutable native locator runs, then finishLocIndexFrom rescans the resulting records to construct the start table. Test inline counts at the maximum possible final precision during no-retirement merges, fold finer counts when duplicates reduce the final bucket geometry, and retain the original retirement/clash fallback. A second variation handles same-bucket bulk spans and standard contiguous prefix sum. Compare a simpler linear finish-time scanner that reads each primary digest's bucket exactly once. All variants preserve output primary/duplicate order, bucket boundaries, filter bytes, clash callback order and record verification.

Native actual physical pack cohorts use genuine 64-byte source/application fragments from five historical ZeroS3 sources, three real compiled Go binaries, and an explicitly assembled real locale corpus. Actual pack builder, publication/readback, exact index reload and sampled native CAS reads. No mock stored offsets. The largest cohort writes eight actual 250,000-row physical packs (264,000,640 file bytes); 1,866,365 exact distinct primary rows plus 133,635 duplicates in the measured merge. Small and synthetic uniform/overlap/retirement controls accompany the actual physical store. Final panels use same-process rotated one-core arms and exact stock merge oracle.

| Cohort | Stock CPU median | Inline count v2 | Linear finish |
|---|---:|---:|---:|
| Synthetic 65,536 | 4.14 ms | 3.47 ms | 3.54 ms |
| Synthetic 400,000 uniform | 21.98 ms | 21.99 ms | 21.43 ms |
| Synthetic 400,000 heavy overlap | 30.79 ms | 30.51 ms | 32.57 ms |
| Synthetic 2,000,000 uniform | 151.13 ms | 121.43 ms | 122.02 ms |
| Actual 375,000 physical rows | 25.96 ms | 26.16 ms | 26.25 ms |
| Actual 2,000,000 physical rows | 198.21 ms | 339.36 ms | 205.77 ms |

All exact native panels pass, including smaller and first prototype receipts. Actual 2M rows allocated the same ~240.58 MB per merge across arms; no retained-memory saving. Inline counts are much slower on the large real cohort despite synthetic 2M gain. Linear scanner fails to reproduce the synthetic gain on actual physical records. Thus **no native default accepted**. Preserve both code variants and the linear-finish oracle in test source. Future investigation should profile actual overlap/run-copy distribution and source/output cache residency before reopening; avoid assuming uniform digest generation reproduces real pack geometry.

Reproduce on exact DF135 owner, Go1.27.0, apply count-final.patch for candidate and current tests. The large holdout uses actual source/binary fixtures from 047/071 and the assembled corpus with exact acquisition manifest in 084; same files, no transformed digests. ZEROS3_LOC85_ROOT points to the fixture tree. First and second panels and actual scale result preserved. No cumulative work.
