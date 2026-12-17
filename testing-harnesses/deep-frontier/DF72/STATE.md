# DF72 state

- Owner token: 501d79d8dba51399b79487b04a0aa006
- Baseline: research/next 08fcb4bc81baa544ca6de6cd497847a66afe47a3 (DF69_COMPLETE DF70_COMPLETE DF69_DF70_INTEGRATED; engine e23656a2)
- Lease: released 2026-12-11 (UTC); integration by DF71 closed
- Status: DF72_COMPLETE (integrated as DF71_DF72_INTEGRATED). Candidate c8e15e9279b1ed0099be94fd4d859311f10a7e82 (zeros3.go sha256 237e85ef…); combined engine 3ae25f557813e380d409464f6cccf385ce22f4d98819c3037891c534d735aec3 published to research/next
- Changes:
  - Ordinary maintenance now compresses fully raw live packs (segments, direct ingest) after a sampled screen: expected gain ≥ 1/4 of the pack. Coded packs are never sampled (DF47 invariant). Online passes have a 4 MiB sampling budget per pass and stay inside the existing caps.
  - `RecompressRaw` is on by default (`-maintenance-recompress-raw`, default true). Quiet active segments ≥ 8 MiB are rotated.
  - New `repack -raw-min-benefit` (default 0.25). `-recompress` and `-maintenance` defaults are unchanged.
  - No format change.
- Qualification:
  - Focused families: 422 pass / 46 skip / 0 fail. Race PASS.
  - All repack-CLI tests pass. validate.sh tier, locality, direct-pack-life, history-life and tier-life all PASS.
  - Static builds for linux amd64/arm64.
  - Same-batch flakes: B4 40/40 and FB03 40/40 pass on both arms; Q60-1 is pre-existing (base 3/6, candidate 4/6). See README and raw/.
- Limits:
  - Reads of compressed packs cost more (small GET p50 6.5 → 17 µs).
  - PUT p99 reaches 5.7–8.6 ms during a pass.
  - Churn costs about 0.15 s CPU per MB saved.
  - Incompressible raw packs are resampled after each restart.
  - Opt-out: `-maintenance-recompress-raw=false` or `-raw-min-benefit 0`.
- Integration risks:
  - The trial merge with research/df71 90155a3c conflicts only in the generated source map and rgProducerSums. After the merge, regenerate with `srcmap.py zeros3.go` and `ZEROS3_PRODUCER_UPDATE=1 go test -run TestDF45ProducerIdentity`; then DF71/DF72/DF45/DF20/B4/FB05 pass (raw/merge-trial.txt).
  - `defaultMaintOptions` changed, so tests that assume default passes leave raw packs alone would see rewrites.
  - The skip-policy.tsv additions and the TestDF20RepackMinBenefit assertion edit touch shared files.
  - Smaller DF71 manifests change pack sizes, not the screen.
- Unfinished obligations: none for DF72. Ideas in IDEAS.md.
- Integration (by DF71; DF71/README.md, DF71/raw/integration/): merged unchanged. TestDF72CompressNearFullDisk got its exact
  skip-policy entry (it passes on a 24 MiB tmpfs); six DF72 raw-pack tests now run CDC-authoritative under the retire-all authority
  lane (they failed there on the DF72 candidate alone: retired stores keep manifests only), with g1_ledger.py rules. Final-tree
  qualification and unresolved prior debt: see DF71/STATE.md.
