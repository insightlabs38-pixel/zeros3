# MA1638: count validated object rows by bucket runs

DF77/78 `6f3505b4ce112793e6ea6245bd2485b0f8933416`.
Change only the checkpoint payload pass, replacing per-row
bucket-string map assignment with one assignment per bucket run.
The unchanged page and payload validation still checks every row.

| Checkpoint | Median cumulative allocation | Median CPU |
|---|---:|---:|
| 1 bucket, 8,192 objects | 20,439,392 -> 20,309,440 B | 27.43 -> 25.82 ms |
| 128 buckets, 4,096 objects | 10,655,920 -> 10,603,216 B | 13.25 -> 11.90 ms |
| 8 buckets, 2,048 objects with history | 11,342,816 -> 11,310,224 B | 11.88 -> 12.08 ms |

Seven interleaved pairs per lane, 126 exact signed reopened GETs
and standard LIST page/count checks. Checkpoints were adopted
in every arm. Zero in the page-read counter means zero later
uncached demand reads; it does not mean the opening validation
read no pages. Allocation counts fell, but allocated bytes and
the history lane were effectively unchanged. Hold a standalone
patch pending the fused structural/payload comparison.
