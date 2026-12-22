# DF135 state

- Status: ACTIVE. Integrator/publisher of group DF132 (slot 1), DF133 (slot 2), DF134 (slot 3), DF135.
- Owner token: df135-011a78f50c62. Lease claimed 2026-12-22T14:21:15Z, expires 2026-12-22T17:21:15Z.
- Baseline pin: research/next 7d140c33f3d0730ef793a643df4e27230477e9d1 (DF128_COMPLETE DF129_COMPLETE DF130_COMPLETE DF131_COMPLETE
  DF128_DF129_DF130_DF131_INTEGRATED, all four leases released), engine blob ed6336f93d887c5e2a3fd119fdcc7c852a18bba4. No recovery needed.
- Checkpoint 1: static-column coder (section 4b3) in the engine: delta frames (envelope version 5, ZW4, feature xd5) and pack
  codec 9 (feature packstatic); tests zeros3_df135_test.go pass; older suites under review (failures of the first run being fixed).
- Interfaces for DF132-DF134: feature names xd5 and packstatic, envelope version 5, magic ZW4, frame mode 64 and pack codec 9 are taken.
- Resolved: DF132 and DF135 both claimed pack codec 8; it is DF132's (packref1), DF135 moved to 9. DF133 has kind 20, source1, ZS3G.
- Remaining: own mission (cost map, mechanisms, held-out confirmation, report); then DF132, DF133 and DF134 READY, integration,
  one validate.sh fast, one validate.sh authority, publication.
