# Range & telemetry audit, 2026-12-16
Native engine owner DF117/118 ad28b485ba392d39b0d001ebfde469ff54dc1ed3.
No deployed policy changes. Distinguish modeled page bytes, signed loopback
transfer, file-interface demand and actual native filesystem blocks.

1. [LR1060](lr1060/README.md) uses the pinned IBM excerpt in the hosted
   sandbox: overlap and repeats common in this excerpt; no adjacent pair.
   [LR1062](lr1062/README.md) holds FIFO/LRU changes and SIEVE promotion:
   byte-bounded SIEVE can regress on these pages.
2. [MA4442](ma4442/README.md) and [MA4448](ma4448/README.md) independently
   sign true remote payloads. Fixed ahead spends more transfer for fewer
   requests and sometimes faster completion. [MA4458](ma4458/README.md)
   finds no monotonic optimum. [MA4460](ma4460/README.md) shows the fixed
   and adaptive floor experiments don't transfer; [MA4462](ma4462/README.md)
   follows repeated remote coverage. Hold default.
3. [LR1064](lr1064/README.md) finds strong selective point-read wins for
   clustered actual Parquet, not analytics-wide wins. [LR1066](lr1066/README.md),
   [MA4450](ma4450/README.md), [MA4454](ma4454/README.md) and [MA4456](ma4456/README.md)
   expose the late-update rewrite and post-GC physical costs. [LR1068](lr1068/README.md)
   shows one small tail keeps much of the read benefit; many tiny tails
   add reader calls. [LR1072](lr1072/README.md) is sensitivity, not policy.
4. [LR1070](lr1070/README.md) separates actual Bloom emission and sort order.
   [LR1074](lr1074/README.md) verifies real interior negative benefits, not
   universal positive-read acceleration. [MA4464](ma4464/README.md) verifies
   signed structural fixtures; only size a producer change after native
   gap geometry demonstrates amplification.
5. If native state is lost, [sealed-engine restore](recovery-pack-audit/sealed-engine-restore-20261216-2236.md)
   reconstructs exact old source without tests/builds. Use published phase
   receipts and the current audit/dot overlay; don't touch research/next.
