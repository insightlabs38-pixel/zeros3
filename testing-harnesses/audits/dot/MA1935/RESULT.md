# MA1935: Decode retained two-level directory directly from verified bytes

Fresh-process open of 40 exact runs, including eight resident wide
directories and four old wide runs whose directories are discarded.
All 40 digests and selected posting answers match. Every offset of
every compact directory matches the stored uint32 position. No
wire-format, file-cache, or query residency policy changes.

| Mode | Median total allocation | Retained directory payload | Median open CPU |
|---|---:|---:|---:|
| MA1931 current typed scratch | 7.22 MB | 2.122 MB | 82.9 ms |
| Verify discarded directories directly from raw bytes | 6.95 MB | 2.122 MB | 89.8 ms |
| Also decode resident wide directories compactly | 5.92 MB | 1.086 MB | 86.0 ms |

Four rotated repeats per mode. One large warm-file timing outlier for
each alternative; allocation stable. Combined mode reduced open
allocation by 18% and retained payload by 49%, not peak RSS.
Those results do not cancel the uniform-query cost in MA1934.
Candidate not selected pending a longer probe comparison; no native
latency improvement claimed.
