# DF143 state

- Status: ACTIVE. Integrator and publisher of group DF140/DF141/DF142/DF143.
- Owner token: df143-9a8e91374822. Lease claimed 2026-12-23T01:31:37Z, expires 2026-12-23T04:31:37Z (renewed before expiry).
- Baseline pin: research/next 8c8941471b643db3f833a6246fb3f0795041c396 (DF136_COMPLETE DF137_COMPLETE DF138_COMPLETE DF139_COMPLETE
  DF136_DF137_DF138_DF139_INTEGRATED, all leases released), engine blob 93e4d6b121baf1c85a95bea369802a5ec3e09c7c. No recovery was needed.
- Own scope frozen at engine blob 84057096874b4edc1d3cb0fa0b9d3138b54a49e4, tests in zeros3_df143_test.go; receipts in raw/. Known limits are in README.md.
- Open: integration of DF140, DF141 and DF142 (all on the same pin, none READY yet), maps and producer sums, cross-scope tests
  (append on a sealed handoff source, over protected packs, beside typed roots), then the two final gates and publication.
