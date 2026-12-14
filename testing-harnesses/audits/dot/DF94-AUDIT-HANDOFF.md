# DF94 independent audit handoff

**Preferred:** [MA3067](ma3067/README.md), one patch against
`2cb714ae5c9124f409be5d433bbe2ff805f057f5`. Do not stack stamped
patches. This incorporates the [MA3046](ma3046/README.md) baseline and
the five qualified snapshot/codec additions as one stamp. The combined
candidate passed 16 focused and 16 race groups, exact zero-fuzz
reapplication, portable restore and both Linux builds. MA3046's earlier
42+42 receipts apply to MA3046, not the expanded release.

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
- [MA3070](ma3070/README.md) is a separate qualified LIST seek scratch patch. It is not in MA3067 and should not be stacked as a stamped patch.
- [MA3083](ma3083/README.md) is the qualified standalone namespace lock-and-first-fill candidate, replacing MA3075 for that experiment. It is not in MA3067. Neither it nor MA3070 should be stacked as stamped patches.
- [MA3084](ma3084/README.md) is a separate qualified one-signal-per-submission write-queue patch. It is not included in the preferred portfolio. Durable timing is a separate gate.
- Apply [the earlier portfolio](DF9293-AUDIT-HANDOFF.md) only if still
  on the DF92/93 owner. No writes off `audit/dot`.
