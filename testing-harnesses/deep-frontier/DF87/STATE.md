# DF87 state

- Owner token: df87-1797112659-19032
- Role: DF87 contributor (verification and integrity execution frontier). Partner and integrator: DF86 (research/df86; integration research/df86-87-integration).
- Baseline: research/next 1e8387833974f850320e4300b07b1a7cdcfc0d91 (DF84_COMPLETE DF85_COMPLETE DF84_DF85_INTEGRATED).
- Lease: active until 2026-12-13T01:10Z (UTC).
- Checkpoint: active; whole-object pass planned (shared-chunk groups, lockstep by offset, Belady budget, pipelined reads, sharded hashers) with planned remote prefetch (page runs, a third of the cache, under the read-ahead control); deep body proofs sized and parallel with a pass-scoped verified-piece pool; equivalence tests in zeros3_df87_test.go; remote lane DF87/code/remote.sh: development numbers only.
- Shared helpers touched (for DF86): authProveWithOutput (sizing split into authCtx.sizeForProof/scanInOrder, behaviour unchanged), authCtx.readPieceOwned (optional pool, nil is a no-op). No sync/replication code.
- Remaining: full-diff review; retirement-mode and regression pass on the final tree; targeted race; final remote and held-out receipts; README/IDEAS; DF87_READY.
