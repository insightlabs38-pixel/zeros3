# DF100 state

- Owner token: released (was df100-c05bea738094; DF100 pair-3 contributor; DF99 is integrator and sole publisher).
- Baseline (common with DF99): research/next 0fdbf475832f35958a30492e6ac991f73e5df0e1 (DF97_DF98_INTEGRATED).
- Lease: released at DF100_READY.
- Status: DF100_COMPLETE (integrated by DF99: DF99_DF100_INTEGRATED, tested tree f4014699; see DF99/STATE.md and DF99/raw/integration-*). Was DF100_READY. Frozen candidate engine d8592b0101591c1c3da3f0eff985cc9399d07923 (zeros3.go blob c362973f99e2891aff19694164a9a72ffda3ea7d); focused regression on ac32b546 (differs only in source-map comments and rgProducerSource). Native 475/12/0; retire-all 471/12/4, the 4 pre-existing (identical on the baseline). Targeted race clean. Details and the integration notes are in README.md.
- Restore witness contract: confirmed by DF99 (its STATE, 20:05Z). Additive amendment for DF99 review: witness_session (O(1) session check, full read as fallback), under the same capability commit_snapshot_witness. Authority-import refusal of non-empty witness fields is DF99's integration item.
- Remaining: none for DF100. DF99 integrates, runs the combined lanes and publishes.
