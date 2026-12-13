# DF90 state

- Owner token: df90-b180fd9dbcc4 (recovery owner; took over abandoned df90-685c1045639b, unrenewed expiry 07:34:27Z, >10 min past at 08:33Z)
- Role: DF90 contributor (portable full and differential bundle processing). Partner and integrator: DF89 (research/df89, integration research/df89-90-integration).
- Baseline: research/next 7359d680a003548b6d5b30f6fac89a08353f1946 (DF88_COMPLETE).
- Lease: active, expires 2026-12-13T09:47:29Z.
- Status: active. Checkpoint: bundle readers decode and check chunk records on workers with in-order delivery (verify 0.40->0.19 s, import into an empty segment-level store 0.50->0.27 s on the go panel). Recovery: the previous environment (scratch logs, stores, binaries) is gone; final native/retire receipts must be re-established. Next: closure risks (stored DEFLATE reuse canonicality, direct pack/inline import format effects), final panels, regression sets, evidence, README/IDEAS.
- Remaining: cost map and panel; inventory/differencing; export data path; import/base proofs; confirmation; tests; README/IDEAS; DF90_READY.
