# DF94 independent audit handoff

**Preferred:** [MA3087](ma3087/README.md), one patch against
`2cb714ae5c9124f409be5d433bbe2ff805f057f5`. It includes [MA3067](ma3067/README.md)
and the checked namespace capture, first-fill sharing and grouped iterator
scratch in one stamp. Do not stack stamped patches. Both Linux builds,
21 normal and 21 race groups, exact inverse to MA3067 before the stamp,
and zero-fuzz reapplication passed. The earlier MA3046 and MA3067
receipts remain distinct.

- Preserves DF94's matching, source-cache cap, and window-index changes.
- Includes [MA3039](ma3039/README.md) and [MA3040](ma3040/README.md);
  the latter's packed-repeat delta improvement remains scoped to
  shared base rows, not incoming parsing or first-write throughput.
- [MA3055](ma3055/README.md) is an independent test-only fix for the
  fast-suite failure: stock failed 31/32 and the bounded fixture
  passed 32/32 under controlled contention, plus 12 normal/race each.
  No production code in this patch. [MA3062](ma3062/README.md)
  reran the full fast test selection: inventory passed; ten independent
  checkout prerequisites were missing. After restoring them,
  [MA3066](ma3066/README.md) passed all 11 fresh targeted tests.
  The entire fast selection was not rerun.
- [MA3041](ma3041/README.md) held the flat snapshot-session index;
  [MA3049](ma3049/README.md) is an independent qualified same-handle identity patch; do not stack these stamped files.
- [MA3057](ma3057/README.md) independently qualifies same-dictionary DEFLATE writer reuse, 6–16% lower two-program allocation with mixed CPU. Included in MA3067, not MA3046.
- [MA3060](ma3060/README.md) independently qualifies the exact forward residual bound; the slower backward variant is absent. Included in MA3067, not MA3046.
- [MA3063](ma3063/README.md) independently qualifies fused reservation for four or more frames: 26–57% lower tested multi-frame allocation, no framing-policy change.
- [MA3064](ma3064/README.md) independently qualifies exact dictionary-index eviction/lazy-filter changes: gram-free encodes saved about 2 MiB and the repeated test shape used 47% less CPU.
- [MA3070](ma3070/README.md) is a separate qualified LIST seek scratch patch. It is already included in MA3087.
- [MA3083](ma3083/README.md) is the qualified standalone namespace lock-and-first-fill candidate, replacing MA3075 for that experiment. MA3087 already includes it and MA3070; do not stack either separately.
- [MA3084](ma3084/README.md) is a separate qualified one-signal-per-submission write-queue patch. It is not included in the preferred portfolio. Durable timing is a separate gate.
- [MA3088](ma3088/README.md) is a separate qualified namespace page-cache patch only for the explicit 1 MiB budget; it leaves the 32 MiB default and MA3087 unchanged.
- [MA3090](ma3090/README.md) separately qualifies smaller queued root metadata; native size fell from 368 to 224 bytes with exact wire and archived payloads. It is not in MA3087.
- [MA3096](ma3096/README.md) separately qualifies exact transaction record roster reservation, with no durability, format or default policy change. Not included in MA3087.
- [MA3097](ma3097/README.md) separately qualifies definite rejection before publication, leaving the next valid write healthy. Do not stack it with another stamped patch.
- [MA3102](ma3102/README.md) separately qualifies bulk DELETE XML reservation, with exact signed and encoding/xml controls. This does not change queue or durability.
- [MA3099](ma3099/README.md) separately qualifies releasing completed queue roots after a real split, with a stock reachability witness and exact successor results.
- [MA3107](ma3107/README.md) separately qualifies the exact bounded one-scan queue cut and preserves real authenticated group results. Included in the separate MA3109 portfolio.
- [MA3116](ma3116/README.md) separately qualifies checked persisted version lookup, with exact signed historical descriptors and restores. No changed locking or format.
- [MA3112](ma3112/README.md) independently qualifies same-array history prefix skipping in graph updates, with exact representation and corruption regressions. Do not combine stamped patches.
- [MA3109](ma3109/README.md) is the one-stamp DF94 write-path portfolio: 40 focused/race groups per phase, exact wire and recovery, both builds. It already includes MA3084/90/96/97/99, MA3102, and MA3107. It is separate from MA3087 and does not apply to the DF95/96 owner.
- Apply [the earlier portfolio](DF9293-AUDIT-HANDOFF.md) only if still
  on the DF92/93 owner. No writes off `audit/dot`.
- [MA3114](ma3114/README.md) independently seals streaming for wide checked base rows, with 16 normal/race checks each, both Linux builds, and unchanged small/overlay behavior. Do not assume a combined stamped patch or timing win.
- [MA3113](ma3113/README.md) matched 1,200 ordered native prune plans in normal/race without applying deletion. Allocation savings are real on the fixture; A/A timings constrain any CPU claim. MA3119 isolates fully protected base rows.

- MA3115 applied real signed holdout: 270 batches and 540 archive checks exact. MA3109 stays a qualified portfolio, not a result for the new owner. Hold combined default absent isolation of small-unit allocation; standard/mixed allocated-byte savings did not imply a CPU/p95 win.
