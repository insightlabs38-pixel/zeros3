# DF124 state

- Status: ACTIVE (even contributor; DF123 integrates, qualifies and publishes).
- Owner token: df124-0b38eeba80e0. Lease expires 2026-12-17T03:41:41Z (UTC), renewed by STATE commits.
- Baseline: research/next fe1f3f017942d4dcfe8c014a63dd1c8ed72c7b94 (DF121_DF122_INTEGRATED, newer than the
  planning snapshot 4b7e0994). DF122 READY and its pair COMPLETE: no recovery. DF123 claims the same pin.
- Latest verified checkpoint: client replay-safe requests, no-answer discovery, lost-commit reconcile (zeros3.go),
  lab code/zeros3_df124lab_test.go.txt; fault matrix measured on base and candidate (receipts pending in raw/).
- Remaining: A lifecycle cost map (CLI start, open/replay, serve ready, first verified GET, shutdown, reopen) with
  oracle; B client request ownership, interrupted/truncated/canceled transfers, retry/unknown-outcome contract;
  C shutdown/drain and resource release under concurrency, SIGKILL separate; D justified changes, mode-correct
  focused tests, README, interface notes for DF123, DF124_READY and lease release.
