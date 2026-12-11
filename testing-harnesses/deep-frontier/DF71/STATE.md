# DF71 state

- Owner token: b76de187cbc23c96141fd9d87b40d002
- Baseline: research/next 08fcb4bc81baa544ca6de6cd497847a66afe47a3 (DF69_COMPLETE DF70_COMPLETE DF69_DF70_INTEGRATED; engine zeros3.go e23656a2…)
- Lease: released 2026-12-11 (UTC); DF71 and DF71–DF72 integration closed
- Role: integration owner for DF71–DF72 (partner research/df72, same baseline 08fcb4bc confirmed)
- Status: DF71_COMPLETE DF72_COMPLETE DF71_DF72_INTEGRATED. DF71 candidate 0837a12cbea67106d1dead40801a48334dd671c5 (zeros3.go 5d9272d9b33f03b8…); published to research/next by fast-forward
- Changes: ZMF4 compact manifests written by new stores (fence manifestbin4, FORMAT manifest_binary "compact"); ZMF2/JSON
  writers and all readers kept; ZEROS3_MANIFEST_BINARY=zmf2 creates a DF40–DF70-openable store; bundle import raises the
  generation's feature; authority revert keeps manifest features. Tests: zeros3_df71_test.go; compat pins in DF40/DF52/DF61
  tests; DF47, FB11, DF57 assertions; skip policy (TestDF65Phases, TestDF67Put/Open, TestDF69Build/OpenRetained).
- Qualification (raw/): codec differential/golden/mutations, fuzz 90 s; TestDF71* store lifecycle and older/pre-feature builds;
  focused 1,040 tests; validate.sh fast; strict root-qualify 2164 pass / 263 skip / 0 unexpected; static; standalone
  linux amd64/arm64. Only failure: TestDF70PrefetchCachedPieces, pre-existing flake (5/30 on the baseline, 6/30 candidate).
- Integration risks: generated rgProducerSource and source map (regenerate); skip-policy.tsv also edited by DF72; DF72
  maintenance/compression reads ZMF4 records (raw records carried, see DF47 test note); prior debt B4/FB03/Q60-1 not touched.
- Remaining: none (DF71 and integration).
- Integration (research/df71-72-integration, base 08fcb4bc): DF71_READY 93836a0f (candidate 0837a12c) + DF72_READY 5c217461
  (candidate c8e15e92). Combined engine zeros3.go sha256 3ae25f557813e380d409464f6cccf385ce22f4d98819c3037891c534d735aec3
  (base + both deltas exactly; source map and rgProducerSource regenerated, producer kind digests unchanged).
  Integration fixes (tests only): DF47PresetKeep setup, TestDF72CompressNearFullDisk skip-policy entry, retire-all CDC-layout
  exemptions + g1_ledger.py rules (README, raw/integration/joint-qual.txt).
- Qualification on the final tree (once each): validate fast; strict root-qualify (0 unexpected skips, 0 failing); authority
  (retire-all strict + native; only Q60-1); joint -race; static; standalone amd64/arm64; G1 ledger with evidence; combined panel.
  Not run: authority-race.
- Unresolved prior debt: Q60-1 TestP3_RepackCrashPointsWithPipelinedStaging heap fault, reached on panic unwinding only and raised by
  compact manifests in that test (GOGC=5 base 2/6, integrated 12/12; default 0/10 vs 1/10; D71-Q); TestDF70PrefetchCachedPieces flake
  (D71-F); G1 ledger has no rule for TestDF64HandlesBounded/SpanDescriptor (D71-G); TestB4InFlightPutAcrossPass and
  TestFB03_ConcurrentSinksLinearizable not touched (both passed in the final lanes).
