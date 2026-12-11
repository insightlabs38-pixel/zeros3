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

Non-overlap: LR426/LR428/LR430 measured decoded RAM windows competing with
typed metadata, not persistent duplicate raw pack bytes. LR432 already
rejected flushing residency at each phase. A useful new test must keep
both RAM settings identical, only price persistent verified local copies,
and include a restart. If it cannot isolate disk bytes from warmed RAM,
do not rerun the old RAM factorial or report a mirror benefit.

Source inspection also found the existing persistent raw remote-page
cache (DF23). It already provides the sparse local mirror. Do not build
a second cache and do not repeat DF23's restart warm-up test. The only
remaining comparison is charging physical cache occupancy against real
recall/re-offload work under fixed on/off locality changes. Use local S3
fixtures only. If the prior physical-accounting and phase receipts answer
that comparison, close without another native run.
