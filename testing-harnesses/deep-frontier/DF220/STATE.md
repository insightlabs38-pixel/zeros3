# DF220 state

- Status: DF220_READY. Contributor slot 1 of group DF220-DF223; DF223 integrates, qualifies and publishes. Report: README.md.
- Owner token: df220-3811a859f74d. Lease RELEASED 2026-12-27T04:21:31Z; renewal stopped.
- Baseline pin: research/next eaaea2a8b29182db693a14507e014b138e35c0a3 (DF216_COMPLETE DF217_COMPLETE DF218_COMPLETE DF219_COMPLETE
  DF216_DF217_DF218_DF219_INTEGRATED, all leases released), engine blob 333791bdbdf441b62a4ef7146493b00e2ccec4fe (source f096e86d).
  Gates there (DF219 raw/gate.txt): authority clean 1410 s; fast FAILED 1 of 3228 (TestDF159Groups, unchanged protection code). Not a clean fast gate.
- Predecessor slot DF216: READY 7fa4fd64, released, integrated in the pin. No recovery needed.
- Candidate: commit 3d09b3577534b72d5824d4f121abc23e7d436f4f; zeros3.go b995d3f1b78e6436830d8578d3b52e3d1516fbe2,
  zeros3_df220_test.go c2b26dc8633e71548bdd1848240d2e7e13e20ac7, lab zeros3_df220_lab_test.go (tag df220lab). The commit after it changes this file only.
- Also changed: STATUS.md, docs ARCHITECTURE, OPERATIONS, ZEROS3_PROTOCOL. No test of others changed.
- Taken: no new section (16zt extended; ownerOps entries in 16zn; Store.ociScope); registry route /v2/NAME/referrers/DIGEST; images endpoint
  chunk=, lacks=1, upload=1 (discovery images 2, also below an owner's prefix); commands oci graph, pull -platform -referrers, serve -auth -tls-cert
  -tls-key, -owner on all oci commands. No store feature, root kind, journal record or format.
- Supplementary items: referrers (identity, traversal, retention) done; native auth and owner scoping done; superseded reconstruction investigated,
  repeated rebuilds removed, single-rebuild cost unchanged and profiled; TLS done with the engine's flags, rule and server, qualified with docker, oras, crane.
- Not run, by assignment: scripts/validate.sh fast and authority. Not regenerated: source map lines, rgProducerSource (TestDF45 producer tests fail
  until then), test costs (seconds in raw/tests.txt).
- Remaining obligations: none.
