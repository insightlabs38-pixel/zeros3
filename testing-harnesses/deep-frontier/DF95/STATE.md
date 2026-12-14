# DF95 state

- Owner token: df95-c66e8aab3389 (DF95 owner; pair-1 integrator and sole publisher; holds the pair coordination lease for research/df95-96-integration).
- Baseline (shared with DF96): research/next 2cb714ae5c9124f409be5d433bbe2ff805f057f5 (DF94_COMPLETE, lease released, published by fast-forward).
- Lease: active, expires 2026-12-14T12:00:00Z (renewed 09:59Z; waiting for DF96_READY).
- Checkpoint: DF95 candidate frozen (engine and tests at the commit carrying this line): C1 dense touch set + C3 inline searches; README, IDEAS, receipts; focused native and retire-all regression PASS.
- Remaining: wait for DF96_READY (research/df96); review its diff and receipts; integrate on research/df95-96-integration; regenerate source/test maps and producer identities from the combined source; run validate.sh fast, combined affected regression, validate.sh authority once each; publish by fast-forward; mark DF95_COMPLETE DF96_COMPLETE DF95_DF96_INTEGRATED and release leases.
