# DF97 state

- Owner token: released (was df97-38dfb1b940ec).
- Role: DF97 owner and pair-2 integrator; sole publisher of DF97/DF98.
- Baseline (shared with DF98): research/next e2a62797afa73f77d7e1a758e43c86e015f99e00 (DF95_DF96_INTEGRATED).
- Lease: RELEASED at publication (pair coordination lease).
- Status: DF97_COMPLETE DF98_COMPLETE DF97_DF98_INTEGRATED. DF97_READY b9257f7c (engine eda56a21). DF98_READY a8fb4bea (engine b72f88b4) reviewed: remote transport only (position-priced demand hedge, per-flow rate, disk-cache statfs grant); no verify, plan, proof or hook-timing hunks, and wholePrefetch/remoteFills are used unchanged. Integrated at 9ab97cc35 on research/df97-98-integration: the only conflicts were the generated source map and rgProducerSource, both regenerated from the combined source (toc_check 55/55 and 40/40; TestDF45ProducerIdentity passes; rgProducerSums unchanged). The tested tree is 9ab97cc35; ef04e7a1 changes only this STATE file (a lease renewal), and later commits are docs and receipts.
- Qualification on 9ab97cc35, each lane once (raw/integration-*):
  - Combined affected regression (DF97 ∪ DF98 selections, 245 top-level tests): native 218 pass / 27 skip / 0 fail; ZEROS3_G1_RETIRE_ALL=1 218/27/0.
  - scripts/validate.sh fast: 2016 pass / 292 skip / 1 fail. The failure is TestDF92LooseInventoryConcurrentPublish, the pre-existing load flake DF95 recorded.
  - scripts/validate.sh authority: native 109/11/0; retire-all 2228/282/1, the same flake.
  - Flake isolation: 0/40 isolated on both the integrated tree and baseline e2a62797. Under load (4 copies + 4 CPU hogs, interleaved), integrated failed 97/240 and baseline 108/240. Not in DF97/DF98 scope; no lane rerun.
- Remaining: none. Published to research/next by non-forced fast-forward from e2a62797.
