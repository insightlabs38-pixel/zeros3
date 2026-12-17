# LR1206: checked Go age bounds, no remote change

Extracted the exact pinned remote cleaning validation and price function. The native scalar test checked 1,260,000 decisions across 5,040 artificial price configurations, fractional/maximum duration, near-week boundary, and int64 byte cases. For 92,740 fixed-endpoint pairs the interior always matched; 33,260 were age-dependent. The narrower zero-minimum, at-most-one-week configuration guard also passed. These are test conditions, not a deployment mix.

Read-only caller review: online maintenance holds maintMu and a maintenance writer lock, serve holds the process's shared LOCK, and the offline CLI remote recall/offload takes that LOCK exclusively. This supports a real paired maintainer fixture; it does not prove every in-process inventory registration or restore path has equivalent lifetimes, nor does this scalar test exercise a real stub. No stat elimination, ordering or economics change was selected.
