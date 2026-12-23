# DF128: exact streaming fingerprint scratch reuse and direct recurrence

Independent accepted native improvement against exact DF135 owner 6a8f18084021014b79f5b379c56c77554baa746e. This addresses the immediate streaming cost of the first fingerprint pass, not the proposed future ingest-time persisted fingerprints. The incumbent authSketchAt uses a ring and the combined sketchFeaturesAt creates a fresh approximately 1 MiB buffer per call. Use one pooled scratch area with bounded carry, append the exact existing tail and run the same rolling hash recurrence over contiguous windows. In the combined path only the previously unvisited sketch windows are examined; region sampling and normalization are unchanged. The ReaderAt requested lengths and order, EOF handling, seed, bottom-k identity and region features remain unchanged. No wire change, no authority proof changes.

## Real multi-object cohorts

Actual locale and CRD files, with every native streaming sketch and region feature compared against independent exact in-memory extraction. Two rotated one-core processes per arm, three observations each. Final stock, pool-only and full runs pass; initial Gateway fixture path was missing in all arms, corrected through a hardlinked exact source view of the independent corpus.

| Actual group | Objects | Allocated stock | Full candidate | Median elapsed stock → candidate |
|---|---:|---:|---:|---:|
| CLDR dates | 1,158 | 1,231,333,688 B | 7,596,312 B | 426→236 ms |
| cert-manager CRDs | 36 | 40,371,584 B | 2,328,040 B | 70→55 ms |
| Prometheus operator CRDs | 50 | 61,976,256 B | 9,137,976 B | 250→189 ms |
| Gateway CRDs | 112 | 123,486,752 B | 5,128,840 B | 114→105 ms |

Actual allocation traffic falls 85–99.4%. These are streaming feature passes at actual object geometry, not whole optimizer/store RSS. Elapsed observations include some surrounding machine load, so also isolate the direct recurrence on real large objects within one process.

## Same-process, one-core alternate arm comparison

The test independently copies the exact owner ring recurrence, compares it to pooled-only and full candidate with rotated order, and checks every feature. Process CPU medians from five trials per arm on one pinned logical CPU:

| Actual source | Stock ring | Pool-only | Full | Allocated stock → candidate |
|---|---:|---:|---:|---:|
| historical 41060620 Go source | 46.34 ms | 49.85 ms | 39.41 ms | 1.743→0.686 MB |
| DF135 6a8f1808 Go source | 42.83 ms | 45.60 ms | 38.01 ms | 1.972→0.915 MB |
| historical 8ac0aa78 Go source | 48.62 ms | 49.92 ms | 50.49 ms | 1.743→0.686 MB |
| authentic 35.37 MB Go1.27 executable | 269.02 ms | 256.46 ms | 206.65 ms | 1.562→0.506 MB |

A substantial allocation gain on mixed real small-object workloads and direct CPU improvement on three of four large lanes; one large source has a small CPU regression (~3.8%). Earlier separate-process results were mixed and retained, not silently discarded. No universal speed claim. Pool-only ablation retained independently, showing the full candidate generally offsets the extra overhead.

The exact native same-process controls include compatibility with active dynamic region-level changes on repeated/periodic large bytes. Existing boundary tests cover 0, 1, 15, 16, 17, 31, 32, 33, 4095 and 1 MiB boundaries, arbitrary fragmented ReaderAt and early source failure. Six concurrent actual source readers verify pooled plain and combined paths. Eight native focused tests in both normal and ZEROS3_G1_RETIRE_ALL=1 pass, including DF128 kept prices, DF129 lifecycle, B7 feature checks, P8 streamed equivalence and regenerated producer identity.

Exact code-only engine blob dff9172b3d9a9ecc045eb90097088342481e3e77; regenerated engine e5f786b1c4adb4893bcc7ec42054d949938fa8aa. Independent code patch SHA-256 9d6a278ff773b9a7fb2cc1efe416b4ff9f415db28f683fcf0491c750c16fa320. Separate derived metadata patch replays byte-for-byte and compiled DF45 verifies.

Reproduce by applying the independent changes.patch and optional producer-derived.patch; regenerate the latter for other owner revisions. Tests in code/ use exact existing corpus acquisition for 047/071 and 065/069/070. ZEROS3_SKETCH75_ROOT points at the historical source/executable tree for same-process and exact concurrency. For small groups create a separate ref64-structured view with the actual Gateway source from 070/ref72; no data edits. Go1.27.0. Pool-only ablation is independently applicable to the pinned owner. No cumulative artifact touched.

The actual concurrent streaming source control also passed under race after rebuilding the standalone test against the final producer identity.
