# MA2147: Verified prototype for bounded victim scratch

Reuse one buffer for multiple ordinary victim groups, clone only winning frames that must survive until append, and reuse decoded entry capacity. For one eligible victim or an oversized frame use the original reading path. Selection, frame checksum checks, retention of deciding tombs, durable append/swap/unlink order, object bytes and file format are unchanged.

[MA2143](../ma2143/) and [MA2146](../ma2146/) measured near-94%, 64%, and 19% allocation reductions (256 KiB fixture, ordinary sparse, ordinary dense respectively). The dense control kept about 420 KB more combined scratch and frame capacity immediately before append, not a measured process peak. Preserve this prototype for comparison, **not a blanket default** while a density-aware variant is checked. The standalone winning-tomb membership check in MA2148 is separate.

Pinned DF81 `4074ce8` produces engine `6f080edf0a14ef2f42e1edbfcde6006d501eaf05`. Eleven focus groups, nine race groups, 144 exact proof/layout and 54 signed responses passed, including online compaction, cross-process grouped publication, active group reclaim, and mixed legacy. Both Linux builds and clean independent staging passed.
