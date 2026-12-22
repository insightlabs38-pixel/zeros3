# DF127 state

- Status: active. Integrator/publisher of group DF126/DF127 (contributor DF126, slot 1). Destination research/next.
- Owner token: df127-40e8216961b1. Lease expires 2026-12-22T08:56:08Z (UTC).
- Baseline pin: research/next acf2bf82de896654b4f975ba9620f85de9106e7e (DF125_COMPLETE, lease released), engine blob
  ced17be5eee2e8db7f1da671a506590c6a7598ba. DF126 claimed the same pin at 700c9f1f. No recovery needed.
- Mechanism chosen: long reads (whole >= 1 MiB, ranges > 1 MiB) of pins, XD and windowed deltas run in 4 MiB windows,
  programs decoded in parallel, copies grouped by base unit so each unit is fetched once (zeros3.go "long reads: window
  execution in base order"). Dev A/B (rdbench, 34 objects): first 0.72x, warm 0.61x, 8 MiB ranges 0.6x, small ranges level.
  zeros3_df127_test.go plus DF125/DF114/DF112/DF110/DF107/DF106/DF36/DF42/DF70/DF79/DF84/DF94/DF96/P2 suites pass; race clean.
- Remaining: rep-backed and nested canonical stores, foreground latency, read-cost signal, source map and producer sums,
  engine freeze, held-out A/B (corpora fetched, not stored or read), README; then DF126 review and integration, one fast
  then one authority gate, publication.
