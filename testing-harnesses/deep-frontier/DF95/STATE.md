# DF95 state

- Owner token: df95-c66e8aab3389 (DF95 owner; pair-1 integrator and sole publisher; holds the pair coordination lease for research/df95-96-integration).
- Baseline (shared with DF96): research/next 2cb714ae5c9124f409be5d433bbe2ff805f057f5 (DF94_COMPLETE, lease released, published by fast-forward).
- Lease: active, expires 2026-12-14T13:30:00Z (renewed 10:20Z; pair coordination lease, integration research/df95-96-integration).
- Checkpoint: DF95 candidate frozen at cebdf5cb (engine), DF96_READY 4bfe1e31 integrated at e46fcf6f (maps and producer sums regenerated); final lanes running on the integration tree.
- Remaining: wait for DF96_READY (research/df96); review its diff and receipts; integrate on research/df95-96-integration; regenerate source/test maps and producer identities from the combined source; run validate.sh fast, combined affected regression, validate.sh authority once each; publish by fast-forward; mark DF95_COMPLETE DF96_COMPLETE DF95_DF96_INTEGRATED and release leases.
