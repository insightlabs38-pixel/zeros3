# DF133 state

- Status: active. Contributor slot 2 of group DF132/DF133/DF134/DF135. DF135 merges, qualifies and publishes.
- Owner token: df133-82b24b1d924e. Claimed 2026-12-22T14:21:07Z, lease renewed 2026-12-22T14:36:38Z, expires 2026-12-22T17:36:38Z.
- Baseline pin: research/next 7d140c33f3d0730ef793a643df4e27230477e9d1 (DF128..DF131 complete and integrated, all leases released),
  engine blob ed6336f93d887c5e2a3fd119fdcc7c852a18bba4. No recovery needed.
- Checkpoint: kind 20 `source` (feature source1), POST /_zeros3/v1/source, `zeros3 source put|adopt` implemented; focused tests
  (zeros3_df133_test.go) pass in both modes. F42/F43 read; MT19937 kept with 512 KiB checkpoints.
- Remaining: economics (server A/B, allocation), held-out producers, floors, portability, transfer/backup, docs, report, DF133_READY.
