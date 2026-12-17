# DF89 state

- Owner token: df89-68515b1d10aa (recovery integrator; took over abandoned df89-1032385c405c, unrenewed expiry 07:29:51Z, >10 min past at 08:34Z)
- Role: DF89 contributor (snapshots, version history and restoration frontier) and DF89/DF90 integrator (research/df89-90-integration). Partner: DF90 (research/df90, portable full/differential bundles).
- Baseline: research/next 7359d680a003548b6d5b30f6fac89a08353f1946 (DF88_COMPLETE).
- Interface note for DF90: DF89 keeps readSnapshotFrame/readSnapshotFrameStat/decodeStoredSnapshot semantics and the portable legacy frame bytes unchanged; no snapshot publish/page-layout change. DF89 adds an internal validated-catalog memo used by scheduled marks, list and summaries only (keyed by the SHA-256 of the exact stored bytes, pages re-read and re-authenticated); bundle export/import keep the full reader (readSnapshotFrameStat only seeds the memo after its full validation).
- Lease: released.
- Status: DF89_COMPLETE DF90_COMPLETE DF89_DF90_INTEGRATED. Integrated tree f040c7f5962aef5a05f2280683e1dc023d55b792 (tested; later commits are docs/STATE only) published to research/next by fast-forward. DF89 candidate 7b8304d73b4bf91cf2404697398d592ca24250fe; DF90 candidate 7bc7a8e9e0e25e7d5abf4e78958f5c2e7fc42b17. Receipts: raw/integration-*.
- Remaining: none.
