# DF127 state

- Status: active. Integrator/publisher of group DF126/DF127 (contributor DF126, slot 1). Destination research/next.
- Owner token: df127-40e8216961b1. Lease expires 2026-12-22T10:15:00Z (UTC), renewed 07:14Z.
- Baseline pin: research/next acf2bf82de896654b4f975ba9620f85de9106e7e (DF125_COMPLETE, lease released), engine blob
  ced17be5eee2e8db7f1da671a506590c6a7598ba. DF126 claimed the same pin at 700c9f1f. No recovery needed.
- Mechanism chosen: long reads (whole >= 1 MiB, ranges > 1 MiB) of pins, XD and windowed deltas run in 4 MiB windows,
  programs decoded in parallel, copies grouped by base unit so each unit is fetched once (zeros3.go "long reads: window
  execution in base order"). Dev A/B (rdbench, 34 objects): first 0.72x, warm 0.61x, 8 MiB ranges 0.6x, small ranges level.
  zeros3_df127_test.go plus DF125/DF114/DF112/DF110/DF107/DF106/DF36/DF42/DF70/DF79/DF84/DF94/DF96/P2 suites pass; race clean.
- Second mechanism: exact DEFLATE replay (canonical gzip/zip) searches by longer hashes, keeps its chains from unit to
  unit and decodes no unit twice; entries leave a ZIP as they are ready (zeros3.go "repIRlongChains"). Encoding and
  stored bytes unchanged. Dev, canonical echarts tgz / sqlalchemy wheels: warm 0.73x / 0.52x, first byte 0.19x / 0.18x.
- DF126 (df15c14f) is reviewed and merged. The combined engine is frozen: source map and producer sums regenerated, long
  reads leave one core to other requests while such arrive. Race and retire-all checks of the changed paths pass.
- The first held-out run found a regression (100 MB ELF, depth 2: 2.5x CPU). Sparse units ("authLongPart") fix it; the
  engine is frozen again. That set now counts as development data; corpora.tsv has a second one, fixed before its fetch.
- A/B on the second set, canonical held-out bodies and the read-cost fit are done (README.md, raw/).
- Remaining: on the frozen combined tree one fast gate, then one authority gate; publication to research/next.
