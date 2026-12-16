# DF115 state

- Status: ACTIVE (odd integrator; partner DF116 construction/admission). Not yet DF115_READY.
- Owner token: df115-0ebcaca7162a. Lease expires 2026-12-16T12:54:25Z (UTC), renewed by STATE commits.
- Baseline: research/next 19eb389ce10e6dc48ac7e71e9ba50af748287a9d (DF114_COMPLETE; DF112/DF113 integrated at
  748c359b). Proposed shared baseline for DF116; no research/df116 existed at claim (11:11Z) or at 11:39Z.
- Corpora: dev d-blogs (cfahlgren1/hub-stats blogs.parquet, 6 commits <= 2026-12-01) rewritten as labeled
  g-blogs-{pa,polars,duck}-{brotli,lz4}. Held-out, named before fetching: h-issues (open-source-metrics/issues,
  5 keys x 5 commits, DF113_UNTIL=2026-12-01) rewritten as hg-issues-pa-brotli / hg-issues-pa-lz4.
- Latest verified checkpoint: engine hard-page memo (repPQdecodeRangeMemo) with TestDF115PageMemo and
  TestAuthorityDF115HardPageMemo; focused regression subset PASS; producer source digest regenerated (sums
  unchanged); toc_check PASS. Lab evidence in raw/lab (memo A/B serial/random/whole, Brotli program economics,
  LZ4 warm-up negative, verified minimal LZ4 restart state).
- Remaining (in order):
  1. LZ4_RAW page checkpoints in the engine: minimal restart state (entries accepted after the anchor) in the
     fragment directory beside ZCk, fenced like DF113's recipe flag; range replay from the checkpoint with early
     stop at the range end; old-reader refusal, malformed/truncated state, differential and fuzz tests; measure
     cold first-sight 4 KiB reads (expected bound: the 40% replay share of a cold LZ4 read) and recipe bytes.
  2. Brotli: program option stays measured (README B); hand DF116 the per-page numbers (program 0.58-0.76 of page
     bytes, 5.6-10.5x faster replay; memo makes repeat reads ~copy) for read pricing; SST LZ4 blocks: check the
     memo/early-stop relevance on the in-tree RocksDB fixtures.
  3. DF115_READY; wait for DF116_READY and released lease; integrate on research/df115-116-integration; regenerate
     producer identity and toc; validate.sh fast and authority once each; publish by fast-forward.
