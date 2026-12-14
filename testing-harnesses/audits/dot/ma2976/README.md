# MA2976 · Native compact inventory saves heap, not dependable time

20,000 actual ext4 loose files; quiet and 2,500-candidate reclaim
lanes, five interleaved pairs and a same-path A/A. All 270
captures had the same ordered candidates and directory counts.
The candidate and map followed identical fresh file checks and
eligibility. Physical retention here is inventory state, not
whole-store RSS.

| Native lane | Compact sampled heap | Rotation CPU / wall | A/A CPU / wall | Full build wall |
|---|---:|---:|---:|---:|
| Quiet | 0.825× | 1.000× / 0.990× | 0.897× / 0.889× | 0.996× |
| Reclaim | 0.865× | 0.880× / 0.892× | 0.909× / 0.918× | 1.062× |

Heap was lower in all ten comparisons. Rotation timing lies
near the placebo movement; no production throughput claim.
The separate candidate oracle passed explicit/scheduled,
out-of-band rotation, overflow, restart and concurrent
publication. It changes only the pinned oracle's test-only
phantom injection/lookup to the experimental representation.
The initial native timings were not rerun.

This arm builds maps and then converts them. MA2977 directly
builds rows from the same canonical directory enumeration to
test whether removing that temporary structure helps.
