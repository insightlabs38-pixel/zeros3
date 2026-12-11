# LR444: cap-aware local read acceleration vs repeated whole-pack moves

[MOST, FAST '26](https://www.usenix.org/conference/fast26/presentation/tu)
uses bounded mirroring across heterogeneous capable devices to absorb
shifts in hot reads. [ByteTier, FAST '27 prepublication](https://www.usenix.org/conference/fast27/presentation/huang)
separates staging and later placement. Those experiments use different
hardware and consistency contracts. Do not copy reported throughput,
speedup, failure policy, or propose new replicas by default.

The candidate is an attribution experiment only. Traverse frozen real
release-history pack indexes and replay exact signed small/large reads
under rotating and stable popularity. Compare per-pack promotion/reversion
with retaining only hot verified windows under the same 1/4/8 MiB disk
cap. Price duplicate bytes over time, predicted source bytes, apply write
bytes and delayed first-use; keep source authority, recall, GC and caches
unchanged for the replay. Use physical existence/immutability to check
whether prior LR426/428 cache results already rule it out. No disk-device
WAF, public remote traffic, deployment or filesystem format change.
Close as a no-transfer if benefit reverses when charging stale/idle mirror
bytes or adding a zero-reuse control.
