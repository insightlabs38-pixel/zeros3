# MA1635: reuse verified read buffers in DF78 multipart work

Pinned DF77/78 `6f3505b4ce112793e6ea6245bd2485b0f8933416`,
engine blob `4eda202b6796f965c3d532772ecff10648ae3a61`.
Reuse private, bounded buffers for reads by the seam-aware
assembler and by the background prefix hasher. The digest,
length, pack proof and ordinary fallback checks remain in place.

| Signed completion workload | Allocated B, baseline -> trial | Median CPU |
|---|---:|---:|
| Aligned, 2,000 refs | 69,091,400 -> 1,096,280 | 93.7 -> 82.0 ms |
| Misaligned, 277 refs | 10,961,344 -> 725,288 | 17.2 -> 14.2 ms |
| Reopened before complete (no prefix state) | 19,993,576 -> 3,658,128 | 31.1 -> 27.2 ms |
| Zero body, 72 refs | 21,984,480 -> 2,790,312 | 34.4 -> 30.5 ms |
| Small, 8 refs | 789,824 -> 428,928 | 1.23 -> 1.15 ms |

Seven interleaved pairs, 70 successful signed completions and
exact signed 4 KiB reads. Canonical chunk lists and object SHA-256
match ordinary ingest. The process-wide allocation window can
include background prefix work still active at completion; the
separate reopened lane cannot. These are cumulative allocation
figures, not peak RSS or a whole-upload speed claim.

No patch recommendation until standalone race, producer and
Linux qualification.
