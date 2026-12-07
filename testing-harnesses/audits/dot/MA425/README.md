# MA425: bulk replay of unaligned copies in bit-patch frames

**Native scope only, not selected.** Use little-endian 64-bit shifted assembly for groups of eight output bytes, and the existing byte path for the remainder. Aligned COPY, exact size and source bounds, frame authentication, compression format, trailer and relative offset arithmetic are unchanged. Always require the same caller-verified source bytes and complete per-frame SHA-256.

All offset shifts 0–7, both relative/absolute modes and fixed edge lengths through 32 KiB matched the original. GF2 native authority and shifted-program, GF8 boundaries, and DF45 producer identity passed. The 4 KiB one-COPY microbench median fell from 5.73 to 2.43 µs; the 32 KiB lane from 51.49 to 45.58 µs with much more timing variance. Allocations are unchanged. This is not a signed read or optimizer throughput gain. Bench real bit-patch catalogs and decoder CPU share before selecting or combining with operation-local decoder work.

Reproduce on MA415 by applying native-candidate.patch and copying the reference and tests. Run go test -run '^TestMA425ShiftedCopies$' -bench '^BenchmarkMA425ShiftedCopies$' -count=3 -benchtime=100ms.
