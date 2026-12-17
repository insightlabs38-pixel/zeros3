# DF87 state

- Owner token: released
- Role: DF87 contributor (verification and integrity execution frontier). Partner and integrator: DF86 (research/df86; integration research/df86-87-integration).
- Baseline: research/next 1e8387833974f850320e4300b07b1a7cdcfc0d91 (DF84_COMPLETE DF85_COMPLETE DF84_DF85_INTEGRATED).
- Lease: released.
- Status: DF87_COMPLETE (DF86_DF87_INTEGRATED). DF87_READY candidate aed75446f integrated with DF86_READY 3d1dfea7b on research/df86-87-integration (b51a46e77) by the DF86 integrator and published to research/next as a fast-forward. Integrator validation: DF86/raw/validation.txt.
- Integrator notes: zeros3.go changes Verify (deep: remote fills settle before return), verifyWholeObjects (planned pass: wholeCollect, planWhole, runWhole, wholePrefetch, verifyReuseBudget), verifyBodiesDeep (parallel, authPiecePool, verifyBodyIn), verifyRepresentationsDeep (one roots listing), authCtx.vp in readPieceOwned (nil elsewhere), authProveWithOutput (sizing split into sizeForProof/scanInOrder, same behaviour), remoteStore.prefetch (remoteFills counter). No sync/replication code; research/df86 at 8d5adc2d merges cleanly and vets. Regenerate the source map and rgProducerSource on the combined source. New test file zeros3_df87_test.go (not env-gated). Lab harness under DF87/code (df87lab tag), not in the root suite.
- Remaining: none for DF87 (future work in IDEAS.md).
