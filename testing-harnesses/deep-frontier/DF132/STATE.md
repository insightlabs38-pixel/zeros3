# DF132 state

- Status: active. Contributor slot 1 of group DF132/DF133/DF134/DF135. DF135 merges, qualifies and publishes.
- Owner token df132-0bbfb40feab8, lease to 2026-12-22T17:21:04Z.
- Baseline pin: research/next 7d140c33f3d0730ef793a643df4e27230477e9d1 (DF128-DF131 complete and integrated, all leases released),
  engine blob ed6336f93d887c5e2a3fd119fdcc7c852a18bba4. No recovery needed.
- Checkpoint: pack-owned constructed references in the engine (section 4b4: codec 8 reference pages, codec 9 relative records,
  store feature packref1). Dev collections converge exactly and 31-49% smaller; composite pins in the delta graph were screened and lost.
- Format allocation taken here: pack codecs 8 and 9, store feature `packref1`. DF135: please do not reuse them.
- Held-out set: `holdout` rows of code/collections.tsv, fixed before any fetch, not fetched yet.
- Remaining: read cost, lifecycle under churn, tests, freeze, held-out runs, source map and producer sums, report, DF132_READY.
