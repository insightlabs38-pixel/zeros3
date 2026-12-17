# DF123 state

- Status: INTEGRATING on research/df123-124-integration (DF123_READY 909e8ee8 + DF124_READY dbcaba76); lease retained (odd integrator and sole publisher of DF123/DF124).
- Owner token: df123-965912b7d4ef. Lease expires 2026-12-17T05:20:11Z (UTC), renewed by STATE commits.
- Baseline: research/next fe1f3f017942d4dcfe8c014a63dd1c8ed72c7b94 (DF121_COMPLETE DF122_COMPLETE
  DF121_DF122_INTEGRATED, both leases released). DF124 uses the same pin.
- Candidate: b8e9e01c13bbcff1a3b52c40f9f8c8dd4d2b28bb (engine, tests, README, receipts). Contributor checks only: focused tests in both modes,
  panels. No validate.sh gate run yet; the combined candidate is qualified once at integration.
- Remaining: validate.sh fast and validate.sh authority once each on the combined tree; fast-forward
  research/next; release.