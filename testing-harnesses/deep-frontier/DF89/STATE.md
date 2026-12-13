# DF89 state

- Owner token: df89-68515b1d10aa (recovery integrator; took over abandoned df89-1032385c405c, unrenewed expiry 07:29:51Z, >10 min past at 08:34Z)
- Role: DF89 contributor (snapshots, version history and restoration frontier) and DF89/DF90 integrator (research/df89-90-integration). Partner: DF90 (research/df90, portable full/differential bundles).
- Baseline: research/next 7359d680a003548b6d5b30f6fac89a08353f1946 (DF88_COMPLETE).
- Interface note for DF90: DF89 keeps readSnapshotFrame/readSnapshotFrameStat/decodeStoredSnapshot semantics and the portable legacy frame bytes unchanged; no snapshot publish/page-layout change. DF89 adds an internal validated-catalog memo used by scheduled marks, list and summaries only (keyed by the SHA-256 of the exact stored bytes, pages re-read and re-authenticated); bundle export/import keep the full reader (readSnapshotFrameStat only seeds the memo after its full validation).
- Lease: active (pair lease held until integration closes), expires 2026-12-13T12:14:40Z.
- Status: DF89_READY; integration in progress on research/df89-90-integration (frozen integrated tree f040c7f5, combined regression native 296/7/0, retire-all 290/6/0; running validate.sh fast and authority). Candidate 7b8304d73b4bf91cf2404697398d592ca24250fe (zeros3.go blob ca92a9bb) on baseline 7359d680; later DF89 commits touch only DF89 docs and STATE. See README.md.
- Remaining (integrator): poll for DF90_READY; review DF90 diff; integrate both READY SHAs on research/df89-90-integration; regenerate source map/producer identity; combined check; validate.sh fast, combined affected regression, validate.sh authority once each; publish research/next by fast-forward; DF89_COMPLETE DF90_COMPLETE DF89_DF90_INTEGRATED.
