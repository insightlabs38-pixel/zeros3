# DF44 frozen confirmation (h44), committed before the holdout fetch

- Incumbent: research/next 1d9128d5 (DF43 close), zeros3.go sha256 5f0c4694...
- Candidate: zeros3.go sha256 6f37d7ec26fd3285... (commit after 0ef486a; prepared-context native DEFLATE for
  pack records <= 4 KiB: independent, DF35 preset and packPriceLen). No parameter changes after this file.
- Harness: `code/zeros3_f16_cost_test.go.txt` (sha256 6ad2e75d88add5ba...), built with `-tags f16cost` against each engine;
  lane v1, F16_MAINT=1 (gc, repack -compress -recompress, compact, gc), F16_VERIFY=1, F16_COLD=1 (tier policy cold for
  current+history, rebalance -apply). `code/ab.sh` alternates arms (base,cand / cand,base) per family, 3 reps.
- Hypothesis: the stdlib writer re-primes the 16 KiB DF35 context per record; a prepared immutable context removes
  that cost with no byte loss and no format change.
- Cohort (`code/fetch_df44.py h44`, packages never fetched by an earlier DF, F-audit or Dot cohort): H44-svg
  (lucide-static 0.460.0), H44-ant (@ant-design/icons-svg 4.4.2), H44-estk (es-toolkit 1.30.0), H44-units
  (cldr-units-full 45.0.0 JSON), controls H44-wasm (esbuild-wasm 0.24.0, large binary + small JS), H44-rnd (6 MiB
  random); labeled synthetic small objects synth:30000:768:44.
- Small-object families: H44-svg, H44-ant, H44-estk, synth. Controls: H44-units, H44-wasm, H44-rnd.
  (If a family turns out to have < 64 objects <= 4 KiB it is reported as a control, not dropped.)

Rules (medians of 3 interleaved reps per family and arm; ratios candidate/incumbent):
- R1 exactness: every lane passes F16_VERIFY (every object read back by SHA-256) and verify_deep after maintenance
  and after cold; no failed lane.
- R2 maintenance CPU (user+sys of gc+repack+compact+gc), small-object families: geomean <= 0.70, each <= 0.90.
- R3 store allocated bytes (st_blocks) after maintenance: each family <= 1.005; small-object aggregate <= 1.000.
- R4 controls: maintenance CPU each <= 1.10; allocated bytes after maintenance and after cold each <= 1.005.
- R5 reads after maintenance: GET p50 geomean over all families <= 1.10; HEAD p50 geomean <= 1.10.
- R6 cold rebalance CPU geomean <= 1.05 over all families; allocated bytes after cold each <= 1.005.
- R7 ingest (PUT) CPU geomean <= 1.05.
A failed rule is reported as failed; no rule is changed after the fetch.
