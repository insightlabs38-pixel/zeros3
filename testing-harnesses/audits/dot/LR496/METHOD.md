# LR496: retain the signed trace but observe its actual grouped packed reads

LR495's single-record observer missed the manifestReader.fetchRun branch. The test-only fixture adds successful decoded packed-run events with the same logical digest and stored-byte accounting used by the single-record callback. It does not alter any serve, cache, codec, or verification decision. 4 KiB requests stay on the serial reader; the test tracks how many individual records came from grouped runs. This is still an application packed-read trace, not a physical read count.

Reuse LR495's exact release archives, seeds, warm-set scores, and stable/shifted/uniform traffic. Train on the same old store with normal data chunk cache and with that application cache disabled, repack once, then read both controls on the same immutable new store. Metadata cache and kernel page cache settings are unchanged. Compare coverage only within a cap and holdout, report chosen file bytes, and separately record whether 256 counters genuinely differ from 4,096. Treat an all-fit case as a clipping control rather than a deployment claim.

This is an offline reopen forecast. Normal cache instances start cold per replay phase. A live online rewrite may preserve digest-keyed cache state in place, so do not transfer these estimates to uninterrupted online traffic.
