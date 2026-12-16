# DF115 state

- Status: ACTIVE (odd integrator; partner DF116 construction/admission).
- Owner token: df115-0ebcaca7162a. Lease expires 2026-12-16T12:45:13Z (UTC), renewed by STATE commits.
- Baseline: research/next 19eb389ce10e6dc48ac7e71e9ba50af748287a9d (DF114_COMPLETE; DF112/DF113 integrated at
  748c359b). Proposed shared baseline for DF116 as well; no research/df116 existed at claim time.
- Latest verified checkpoint: hard-page memo in the read cache (repPQdecodeRangeMemo), TestDF115PageMemo and
  TestAuthorityDF115HardPageMemo pass; lab cost map and Brotli program/LZ4 warm-up measurements in raw/lab.
- Remaining: A cost attribution (Brotli/LZ4 Parquet, SST, assets); B Brotli decision program / checkpoints and LZ4
  restart index vs explicit decisions; C replay kernel profile and adoption; D closure tests; DF115_READY; wait
  DF116_READY; integrate on research/df115-116-integration; fast + authority; publish.
