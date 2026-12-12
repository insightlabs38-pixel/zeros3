# LR685: Invalidation grouping versus space actually occupied

[MINOS, FAST '27 prepublication](https://www.usenix.org/system/files/conference/fast27/fast27spring_prepub-guo.pdf) separates many virtual classes from a constrained physical stream budget and tunes stream boundaries to balance GC writes against spare space. [DOGI, FAST '26](https://www.usenix.org/system/files/fast26-kim-jeeyun.pdf) similarly finds that finer separation can amplify misclassification. These papers address block invalidation; ZeroS3 authority groups instead contain durable per-content metadata, and space in a partially filled group still counts. This is a transfer test, not a reproduction of either allocator.

## Replay

`python3 replay.py LR631_CORPUS` emits 135 rows: three official public source families, stable/drifting/uniform synthetic republication schedules, three target sizes, and five stream policies with 12,000 writes each. Each content identity is a SHA-256 of actual source bytes; there is no assumption that a new file version at the same path invalidates a different digest. Input sizes charge current pin/frame fields for a 1 KiB piece sensitivity, and each segment charges real header/seal descriptor fields and a 4 KiB file-block floor. Compare stock-like single-stream FIFO, two/four causal streams using past replacement gaps, and two/four hindsight streams (same causal cut points, next observed replacement known; no proof of optimality). GC runs at fixed write counts. No engine code, tombstone protocol, ext4 extents, sync latency or format change is modeled. Peak is sampled just before each maintenance pass; it is not continuous peak or measured filesystem usage.

| Ordinary 1 MiB groups, four causal streams | Copied frame bytes | Peak sampled alloc | Final alloc |
| --- | ---: | ---: | ---: |
| Stable hot set | 0.939× | 1.010× | 1.323× |
| Drifting hot set | 0.933× | 1.065× | 1.295× |
| Uniform | 0.971× | 1.056× | 1.145× |

Medians of paired family ratios. Even four hindsight streams give 1.57–1.71× final space at the same target. The aggressive small 64 KiB uniform holdout can halve copied bytes with hindsight (0.484×), yet still prices 1.40× final space. Multiple partial groups change the metric enough to reject stream proliferation as a default. The sharper next question is whether a *single* append stream benefits from bounded offline reordering without extra partial groups or tombstone/ordering changes, measured physically on a retention replay. Useful when copied bytes dominate, not interchangeable with durable space savings.
