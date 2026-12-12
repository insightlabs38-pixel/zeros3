# MA1868: Exact signed reads during a fixed batch of deep checks

Stock DF79 compared to clean MA1863, six rotated pairs per layout,
fresh processes on generated ext4 stores. Four deep Verify passes run
with two paced in-process signed range readers (224 reads per arm).
All 96 Verify reports matched each arm's exact reference report; all
5,376 signed ranges returned exact bytes.

| Source layout | Verify elapsed, stock→scratch | Median whole-trace p95 | Total measured allocation |
|---|---:|---:|---:|
| Raw 64 KiB | 275→162 ms | 680→323 µs | 357.40→29.24 MB |
| DEFLATE 64 KiB | 428→299 ms | 1284→777 µs | 372.55→35.69 MB |

The whole-trace p95 includes requests finishing after Verify. In the
compressed lane, the median overlapping count changed from 224 to 70,
and the separate overlap-only medians went 1284→1763 µs. Those samples
are not matched, so there is no demonstrated latency improvement
conditional on both variants still verifying. One raw run also had
a large timing outlier. This is an in-process workload, not a network
or production p95 claim.

Keep the fixed-count result separate from a sustained-verify test that
holds contention throughout the same client trace. Reproduce from
stock and MA1863 with the adjacent Go test and launcher, plus LR596 corpus.
