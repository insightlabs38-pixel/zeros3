# DF95 state

- Owner token: released (was df95-c66e8aab3389).
- Role: DF95 owner and pair-1 integrator; sole publisher of DF95/DF96.
- Baseline (shared with DF96): research/next 2cb714ae5c9124f409be5d433bbe2ff805f057f5 (DF94_COMPLETE).
- Lease: RELEASED at publication (pair coordination lease, was expiring 2026-12-14T13:30:00Z).
- Status: DF95_COMPLETE DF96_COMPLETE DF95_DF96_INTEGRATED. DF95 candidate cebdf5cb. DF96_READY 4bfe1e31 (engine 5ebf9e22) reviewed: cache admission only (probe-only background readers, pooled plan-cache flate writer), no rgEval/search/objective hunks. Integrated at e46fcf6f on research/df95-96-integration; source/test maps, rgProducerSums and rgProducerSource regenerated from the combined source. The tested tree dffa1404 differs from e46fcf6f only in this STATE file; later commits are docs and receipts.
- Qualification on dffa1404, each lane once (raw/integration-*):
  - Combined affected regression (272 tests): native 245 pass / 27 skip / 0 fail; ZEROS3_G1_RETIRE_ALL 245/27/0.
  - scripts/validate.sh fast: PASS (2005/292/0).
  - scripts/validate.sh authority: native 109/11/0. Retire-all 2216/282/1. The failure is TestDF92LooseInventoryConcurrentPublish, a pre-existing load flake: isolated 0/40 on both trees; under load integrated 83/480 vs baseline 85/480. Not in DF95/DF96 scope, and no rerun.
- Remaining: none. Published to research/next by non-forced fast-forward from 2cb714ae5.
