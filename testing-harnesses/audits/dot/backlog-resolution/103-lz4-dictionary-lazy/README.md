# MA80-02: lazy Brotli dictionary for Parquet LZ4-only analysis

Independent comparison on owner DF135 `6a8f18084021014b79f5b379c56c77554baa746e` / engine `09f279f0e8ef237400e423185b922abaf96ff9e2`. Only the irrelevant dictionary initialization in the LZ4_RAW analyzer is removed. Every Brotli analyze/replay path still initializes and verifies its original dictionary; LZ4 decode, predictor, explicit recipe, and byte-identical replays are unaffected.

## Real producer qualification

PyArrow 22.0.0 generated seven actual Parquet files over 6,000 public Apache, HDFS and Linux LogHub records, with multiple row groups, varied page sizes and dictionary settings, LZ4_RAW, Brotli q6, Snappy and a mixed-codec file. The producer independently re-read and compared every table before native testing. Producer hashes and exact fixture-generation source are included. The original installed Arrow dependency is only an experimental fixture producer, not a ZeroS3 dependency.

Every stock/candidate fresh-process pair reproduced the same native recipe identity, component identity, codec counts and full input content. Native full and selected range reconstruction passed with one and four replay workers. The candidate avoids initializing the dictionary for all exclusively LZ4, but the first true Brotli page still initializes it, including after LZ4. The mixed file (72 native LZ4 pages and 48 native Brotli pages) retains both paths.

| Case | Stock cold allocation | Candidate cold allocation | Result |
|---|---:|---:|---|
| Small LZ4 10 logical pages | 1,070,032 B | 431,176 B | −59.7% |
| Large LZ4 120 logical pages | 25.61–25.76 MB | 24.90–25.19 MB | less allocation, mixed wall |
| Plain LZ4 60 logical pages | 17.10–17.17 MB | 16.38–16.46 MB | less allocation, noisy wall |
| Mixed / Brotli | dictionary required | dictionary required | exact codec and recipe identities |
| Snappy | dictionary stays absent | dictionary stays absent | same behavior |

Small cold LZ4 CPU 2.091–2.341 ms → 0.707–0.861 ms, measured in fresh processes; wall/CPU across larger files varied materially, and no broad throughput speedup is claimed. The difference is one-time avoided allocation and initialization, not a per-page saving. The stored global dictionary remains unallocated on an LZ4-only process.

## Replay

Use Go 1.27, the independent changes.patch, and then derived-owner.patch for that specific owner revision. For another owner revision derive its source map and producer identity independently. Use the public LogHub files pinned in producer output, the same corpus paths as earlier unit 093/095 and Arrow 22.0.0. Run `python produce.py fixtures /path/to/f49-measure`. Compile the common test alongside zeros3.go; set ZEROS3_PQ103_ROOT to fixtures and ZEROS3_PQ103_CASES to comma-separated names, with ZEROS3_PQ103_EXPECT_LAZY=1 only for candidate. The normal, retire-all and race lanes are separately recorded. No cumulative patch is changed.

## Disposition

Accepted as an independent engine patch. The narrow removal eliminates approximately 639 KB of total cold allocations for the small LZ4 fixture and avoids leaving the unrelated Brotli state resident. This is not a change to any code or dictionary validation involved in Brotli or LZ4 content reconstruction. Both isolated native focus runs (ordinary/outer-retire) passed all seven producer files plus compiled producer identity; the targeted race run passed LZ4 then Brotli then mixed replay. The outer-retire toggle is only a configuration control for these codec tests, not a claim of a complete authoritative storage lifecycle gate. The ordinary native test instrumentation retains exact content checks and worker comparisons.
