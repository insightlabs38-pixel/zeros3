# DF104 state

DF104_COMPLETE DF105_COMPLETE DF104_DF105_INTEGRATED

- Owner token: released (was df104-795629c030ba; DF104 even contributor; DF105 is integrator and sole publisher).
- Status: DF104_READY, then DF104_COMPLETE at integration. Lease: released (2026-12-15T06:24:06Z).
- Baseline: research/next fd67455d9c279035b245be27afa2ca89ae38c463 (DF103_COMPLETE, engine tree d2829c31).
- Frozen candidate: research/df104 b497aaa6959ac7bc792a6430532de3d08ba3647c.
- Engine paths changed vs baseline: zeros3.go (namespace byte-debt trigger and Journal.end; snapshot root tables for
  every reachability scan, newGraphSnapRoots, reachUpload multipart capture, MA3276 order; decodeBinaryManifestObj
  text-free scan decode; segScan.units, readTxnUnits/decodeTxnUnitMAC, windowed txnSharedView; source map,
  rgProducerSource). Tests: zeros3_df104_test.go (new); zeros3_df93_test.go, zeros3_df75_test.go and
  zeros3_df71_test.go adapted to the renamed option and signatures, with no assertion weakened.
- Producer identity: rgProducerSums unchanged; only rgProducerSource changed.
- Changed interfaces, proof and compatibility notes: README.md. No on-disk format, lock order or commit-path change.
- Trial merge with research/df105 3dfa939db: clean, and the focused tests pass (raw/trial-merge-df105.txt).
- Integration (DF105): merged into research/df104-105-integration; tested SHA 5dfb69ed5c0cff51b2413b8e82ab2a0bdd9655d2,
  validate.sh fast PASS and authority PASS (DF105/raw/qualification.txt). One test needed adaptation:
  TestFB10PartPageReplayAndReconciliation indexed journalRoots' parts as the old part-number map and panicked on
  reachUpload's list (it failed on 352ead7c6 too); it now finds part 1 by number, assertion unchanged.
- Remaining: none. Published by DF105 to research/next.
