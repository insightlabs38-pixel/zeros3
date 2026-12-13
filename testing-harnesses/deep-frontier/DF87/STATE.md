# DF87 state

- Owner token: released
- Role: DF87 contributor (verification and integrity execution frontier). Partner and integrator: DF86 (research/df86; integration research/df86-87-integration).
- Baseline: research/next 1e8387833974f850320e4300b07b1a7cdcfc0d91 (DF84_COMPLETE DF85_COMPLETE DF84_DF85_INTEGRATED).
- Lease: released (DF87_READY)
- Checkpoint: DF87_READY. Candidate aed75446f559868c236f6da3f61268a4dad61b6a on research/df87 (baseline 1e8387833). Locally qualified per README: zeros3_df87_test.go native and ZEROS3_G1_RETIRE_ALL=1; targeted race (DF87, DF80Readahead, DF55DeepVerifyFewGets, P4DeepVerifyParallelEqualsSerial); 217 verify-path tests native pass, retire-all failures equal the baseline's (raw/regression.txt). Not integrated.
- Integrator notes: zeros3.go changes Verify (deep: remote fills settle before return), verifyWholeObjects (planned pass: wholeCollect, planWhole, runWhole, wholePrefetch, verifyReuseBudget), verifyBodiesDeep (parallel, authPiecePool, verifyBodyIn), verifyRepresentationsDeep (one roots listing), authCtx.vp in readPieceOwned (nil elsewhere), authProveWithOutput (sizing split into sizeForProof/scanInOrder, same behaviour), remoteStore.prefetch (remoteFills counter). No sync/replication code; research/df86 at 8d5adc2d merges cleanly and vets. Regenerate the source map and rgProducerSource on the combined source. New test file zeros3_df87_test.go (not env-gated). Lab harness under DF87/code (df87lab tag), not in the root suite.
- Open for the integrator: validate.sh fast, standard non-race authority, combined affected-subsystem regression (deep verify, remote DF55/DF80, authority verify).
- Remaining: none for DF87 (future work in IDEAS.md).
