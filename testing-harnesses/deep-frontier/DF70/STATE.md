# DF70 state

- Owner token: 135d31d3c704a73da858470738975850
- Baseline: research/next 12935983542a73d42cc53c696f36db25150b46e1 (DF67_COMPLETE DF68_COMPLETE DF67_DF68_INTEGRATED)
- Lease: released 2026-12-11 (UTC); DF69 integrates
- Status: DF70_COMPLETE (integrated by DF69 on research/df69-70-integration, see DF69/STATE.md); DF70_READY, candidate 2340819c01f2b54d6571477d0562a23c773a5eba (zeros3.go sha256 02aee751…)
- Changes: authCtx.prefetchPieces takes store-chunk-cache hits inline (workers only for real reads, no second cache probe);
  authObjReader hashes only whole reads (MA45-001); source map and rgProducerSource regenerated (producer sums unchanged).
  Tests/bench: zeros3_df70_test.go, zeros3_df70_bench_test.go.
- Qualification: focused authority/served-read lane, race lane, validate.sh fast, standalone amd64/arm64 (raw/).
- Integration risks: zeros3.go source-map line numbers (entries >= 89000) and rgProducerSource must be regenerated after merging
  DF69; the change is in the authority resolution section (authCtx), disjoint from journal replay.
- Unfinished obligations: none for DF70. Ideas in IDEAS.md.
