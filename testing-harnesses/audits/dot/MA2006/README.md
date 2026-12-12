# MA2006: blocked and native holdouts for exact index-header reuse

Seeded ordinary packs from pinned Go source archive slices:
SSA, net/http and additional standard library code. Each uses
two real pack layouts: blocked DEFLATE and native cold. Replayed
the source body exactly before deriving the read index on ext4.
Across two alignments and four rotated pairs, every candidate
index was byte-for-byte identical to stock.

| Source and codec | ReaderAt calls | Median process CPU |
| --- | ---: | ---: |
| SSA, blocked | 60 → 45 | 0.250 → 0.254 ms |
| SSA, native | 57 → 42 | 0.557 → 0.293 ms |
| net/http, blocked | 91 → 68 | 0.588 → 0.464 ms |
| net/http, native | 88 → 65 | 0.590 → 0.413 ms |
| stdlib-extra, blocked | 84 → 67 | 0.801 → 0.755 ms |
| stdlib-extra, native | 81 → 64 | 0.984 → 1.020 ms |

The repeated pread reduction held across all six cases (20–26%).
CPU was mixed, including two regressions. Only local ReaderAt
requests are measured; this is neither physical device traffic
nor a full offload speedup. All original digest and table
validations remained in use. Keep interpretation scoped to the
verified index build.

Reproduce with DF79, generators MA2002 then MA2005, plus the
MA2005 and MA2006 tests. Set MA2006_EXT4 and the three archive
paths from source-sha256.txt, then run
go test -short -v -run '^TestMA2006SourceArchiveIndexBuildHoldout$' -count=1 .
