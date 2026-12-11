# MA1274: reuse an already-owned pack snapshot for sidecar construction

Test-only experiment on the qualified MA1226 builder (engine SHA-256
`5c88c9b45fed210b15ac530656a7aeae70925bd7251d94027dcc46959fb6d8b3`).
The same builder reads an open file or the identical, already-owned complete
pack snapshot. Six interleaved pairs per lane, two alignments (0 and 8193),
72 paired pack/alignment combinations; every output matched byte for byte.

| Cohort | Packs | Snapshot total | File ReaderAt bytes, two alignments | Median builder CPU, file → snapshot |
|---|---:|---:|---:|---:|
| Raw (curl, Pingora, SQLite release archives) | 3 | 10,949,453 B | 43,777,060 → 0 | 46.49 → 44.19 ms |
| Blocked (native repack, compressible fixture) | 2 | 2,113,999 B | 4,360,822 → 0 | 3.47 → 2.94 ms |
| Native LZRC (DF23 fixture) | 1 | 1,708,804 B | 3,548,022 → 0 | 2.73 → 2.30 ms |

Logical verification bytes were unchanged; only their backing changed.
All 18 paired builder CPU measurements moved downward, but the blocked
first pair had a large outlier. Median allocated bytes were effectively
unchanged. Captured payloads were already resident in both arms, outside
the measured builder allocations; this is not a reason to materialize
otherwise unbuffered packs. Counts are calls into the source file, not
device reads, and two simulated alignments are not one real offload.
All three cohort subtests passed in Go 1.27 on Linux amd64.

Reproduce: apply MA1226 to its pinned base; install MA1232's fixture
helper and this test under its original filename. Stage the pinned
release archives at the logged relative paths (see the MA1226 manifest).
Use the focused command in `run.sh`. No engine patch or default.
