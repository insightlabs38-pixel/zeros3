# DF140 state

- Status: ACTIVE. Contributor slot 1 of group DF140/DF141/DF142/DF143. DF143 integrates, qualifies and publishes.
- Owner token: df140-39c3c3c93efa. Lease claimed 2026-12-23T01:31:06Z, renewed 2026-12-23T02:05Z, expires 2026-12-23T05:05Z.
- Baseline pin: research/next 8c8941471b643db3f833a6246fb3f0795041c396 (DF136_COMPLETE DF137_COMPLETE DF138_COMPLETE DF139_COMPLETE
  DF136_DF137_DF138_DF139_INTEGRATED, all leases released), engine blob 93e4d6b121baf1c85a95bea369802a5ec3e09c7c.
- Predecessor slot DF136 is READY (223e6d3e) and integrated in the pin. No recovery was needed.
- Done: engine sections 15l (snapshot file view) and 16z (volumes) in zeros3.go, zeros3_df140_test.go passes (normal, retire-all, part under -race).
- Next: overlay/fanout selection on dev workloads (code/zeros3_df140lab_test.go.txt), freeze, held-out runs, neighbour tests, docs, report, READY.
