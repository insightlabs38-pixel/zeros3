# MA1811: offline raw staging with bounded private descriptors

Prototype on pinned DF79. In exclusively owned offline raw/hot repack, reuse a private bounded file-descriptor cache during replacement staging only. It is separate from serving descriptors, uses an existing reference-counted lifetime, closes before retirement, and honors cache-off. No data read, header check, hash, pack validation, or publication requirement is removed. Compare real 32,768-record packs, three order-rotated repeats, with 5% or 50% unreferenced chunks.

| Lane | Median whole-repack allocations bytes | Median allocation count | Median elapsed |
|---|---:|---:|---:|
| Sparse dead, 31,128 live | 105.97→94.52 MB | 347,991→254,622 | 165→146 ms |
| Half dead, 16,368 live | 57.21→50.93 MB | 183,156→134,062 | 93→70 ms |

One sparse timing repeat regressed; all half-dead pairs were faster. New cache opened 1–2 private descriptors in single-source lanes. The benchmark does not instrument baseline fresh opens. Physical pack byte counts and copied records match; all 36 signed survivor ranges match after reopen. Separate many-source holdout and concurrency qualification are needed before selecting the patch.

Reproduce by applying the generator to pinned disposable DF79, gofmt, adding the root test and running `go test -short -v -count=1 -run '^TestMA1811OfflineReplacementFDs$'` with default pack FD setting and ext4 **GOTMPDIR**.
