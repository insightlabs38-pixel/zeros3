# LR209: predictive DEFLATE restart indexes for sparse ZIP member replay

**Complete, native predictive replay prototype only.** ZIP replay today starts a DEFLATE member at its beginning; no format change in this test. [The Price of Random Access, September 2026](https://arxiv.org/html/2609.16731v1) characterizes how independently readable granularity changes bytes and access cost for other compressed formats. [Rapidgzip, HPDC 2023](https://arxiv.org/pdf/2308.08955) establishes useful prediction, prefetch and index ideas but reconstructs plaintext rather than original compressed bytes. [Microsoft preflate-rs](https://github.com/microsoft/preflate-rs) separates plaintext from the original compression decisions; [rules_img compact streams](https://github.com/bazel-contrib/rules_img/blob/main/docs/compact-stream.md) instead bind reproducibility to a known compressor and optional digest. For arbitrary ZIPs, keep the original bits as oracle. Do not import either format.

Construct raw DEFLATE with Go, collect the exact native stream recipe and the existing encoder's compressed bit offsets, and compare full replay and 216 randomized/boundary ranges. All ranges match original compressed bytes. Each row reports 24 ranges, mostly 4 KiB, actual requested plaintext bytes (including repeats, not physical bytes) and cumulative range CPU-wall elapsed. Full playback would start from the beginning for each unindexed range. This is in-memory timing, not signed HTTP latency.

| 2 MiB plaintext shape | Checkpoint stride | Index B | Plaintext requested | Range total |
|---|---:|---:|---:|---:|
| text | 1 | 270 | 5.54 MB | 50.0 ms |
| text | 4 | 71 | 10.51 MB | 83.8 ms |
| text | 16 | 17 | 35.45 MB | 265.9 ms |
| mixed | 1 | 206 | 4.83 MB | 42.6 ms |
| mixed | 16 | 17 | 32.32 MB | 230.3 ms |
| mostly stored blocks | 1 | 7 | 17.91 MB | 74.3 ms |
| mostly stored blocks | 4 | 4 | 20.32 MB | 366.8 ms |

A small dense offset table can beat a sparse one, but units are token-oriented, so dense unit offsets do not solve seeking among stored blocks. Next: price a separate block offset lane, include unit/cache and version costs, verify signed read/whole proof, and never assume existing archives have indexes. No selection yet.

Reproduce on the selected MA411 overlay: copy the Go test to the native root and run go test -run '^TestLR209RestartedZipMember$' -count=1 -v.
