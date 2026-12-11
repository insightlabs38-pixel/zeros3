# DF71 state

- Owner token: b76de187cbc23c96141fd9d87b40d002
- Baseline: research/next 08fcb4bc81baa544ca6de6cd497847a66afe47a3 (DF69_COMPLETE DF70_COMPLETE DF69_DF70_INTEGRATED; engine zeros3.go e23656a2…)
- Lease: active until 2026-12-11T06:49Z (UTC) (DF71–DF72 integration, research/df71-72-integration)
- Role: integration owner for DF71–DF72 (partner research/df72, same baseline 08fcb4bc confirmed)
- Status: integration qualifying (authority-race on the final tree); DF71_READY 0837a12cbea67106d1dead40801a48334dd671c5
- Changes: ZMF4 compact manifests written by new stores (fence manifestbin4, FORMAT manifest_binary "compact"); ZMF2/JSON
  writers and all readers kept; ZEROS3_MANIFEST_BINARY=zmf2 creates a DF40–DF70-openable store; bundle import raises the
  generation's feature; authority revert keeps manifest features. Tests: zeros3_df71_test.go; compat pins in DF40/DF52/DF61
  tests; DF47, FB11, DF57 assertions; skip policy (TestDF65Phases, TestDF67Put/Open, TestDF69Build/OpenRetained).
- Qualification (raw/): codec differential/golden/mutations, fuzz 90 s; TestDF71* store lifecycle and older/pre-feature builds;
  focused 1,040 tests; validate.sh fast; strict root-qualify 2164 pass / 263 skip / 0 unexpected; static; standalone
  linux amd64/arm64. Only failure: TestDF70PrefetchCachedPieces, pre-existing flake (5/30 on the baseline, 6/30 candidate).
  Not run: authority, authority-race (to run once on the integrated DF71–DF72 source: format change to every new store).
- Integration risks: generated rgProducerSource and source map (regenerate); skip-policy.tsv also edited by DF72; DF72
  maintenance/compression reads ZMF4 records (raw records carried, see DF47 test note); prior debt B4/FB03/Q60-1 not touched.
- Remaining (DF71 scope): none.
- Integration: claimed; inputs DF71_READY 93836a0f (candidate 0837a12c) and DF72_READY 5c217461 (candidate c8e15e92), both on 08fcb4bc.
  Steps left: merge DF72, regenerate generated tables, review, joint tests, validate fast, authority lane, panel, publish.
