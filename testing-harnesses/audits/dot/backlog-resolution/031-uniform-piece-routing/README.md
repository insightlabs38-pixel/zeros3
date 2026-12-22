# Exact zero-offset-index for fixed-width piece runs

Depends only on unit 030 and the same DF127 current-owner pin. Candidate engine `74827e85f62ca896f52e5be426ed90f5ee55c65c`. Fixed-width authority encoders often emit 32 KiB pieces with a tail. For lists of at least 64 pieces, verify every non-tail extent actually equals the first positive length, tail is positive, and total multiplication is representable; only then use division and exact clamped tail index, no prefix table. Irregular sequences follow unit 030's stock/coarse policy. Existing `authLong.winRecord` clone shares verified geometry via `fork`, now including exact uniform stride; cursor reset, same chunk verification, data cache, prefetch and layout. No probabilistic predictor, format or configuration change.

Current DF127 native owned Store, 60 distinct verified 32 KiB pieces from pinned real source and a 777-byte final piece, scaled repeated logical metadata to 1M pieces; actual 2k random/clustered 4KiB reads with cross-piece boundaries, prefetch, independent reference bytes and exact matching output digest. Three rotated runs against stock and unit 030, all digest controls identical. Fixed shape medians:

| Pieces | Unit030 build alloc B → uniform | Build ms, random | Read ms, random | Clustered read ms |
|---|---:|---:|---:|---:|
| 4,096 | 32,896→128 | 0.024→0.007 | 9.68→8.84 | 10.76→9.46 |
| 32,768 | 262,272→128 | 0.109→0.039 | 7.80→7.05 | 7.12→6.28 |
| 131,072 | 65,664→128 | 0.310→0.202 | 7.66→6.76 | 6.91→6.08 |
| 1,048,576 | 524,416→128 | 3.107→2.172 | 7.88→6.96 | 6.96→6.81 |

Stock 1M fixed index allocated 8,388,608 B; uniform representation has zero stored offset slots (128 B observed object allocation), retains all existing 40-byte pieces only. Variable controls preserve coarse/direct geometry and exact reads, timing variable. This compares real native piece readers on owned stored data but repeats metadata rather than materializing the full logical body. Do not equate stage measurements with universal whole-object speedup. Eight current-owner native focused tests passed in each ordinary and outer-retire lane, including dedicated exact uniform boundary/oversized tail, actual owner long-read clone, irregular predecessor control, ZW1/2/3 long reads and both prefetch lifecycle checks. Accepted as a dependent, exact representation improvement. No change to mutable request data ownership.

Reproduce unit030 native lab against same pinned source and then apply this `changes.patch`; `ZEROS3_BACKLOG_FIXED_PIECES=1` tests uniform with tail, ordinary environment exercises irregular controls. All full raw results in both unit directories. No full gate.

Follow-up race qualification: both fixed and irregular native wide-piece readers passed at 4096, 32768, 131072 and 1048576 extents, including independently verified random and clustered reads. See raw/piece127-race-{0,1}.txt.
