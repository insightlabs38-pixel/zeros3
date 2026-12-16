# DF115 state

- Status: DF115_READY, candidate 6f7679a3 (6f7679a3c19784f4ec7bf14b082968202b925a6d). Integrator lease kept; waiting for DF116_READY.
- Owner token: df115-0ebcaca7162a. Lease expires 2026-12-16T13:09:46Z (UTC), renewed by STATE commits.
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
  1. Wait for DF116_READY on research/df116 with its contributor lease released (poll every 5 minutes; renew this
     lease). research/df116 claimed df116-caaf27650dfc on the same baseline 19eb389c (agreed); ACTIVE at 11:54Z.
  2. Integrate on research/df115-116-integration from 6f7679a3 + DF116_READY; resolve shared interfaces (hard-page
     read prices with the memo, README B/C numbers); regenerate producer identity (ZEROS3_PRODUCER_UPDATE=1
     TestDF45ProducerIdentity) and check toc; interaction tests only; validate.sh fast and authority once each.
  3. Publish by non-forced fast-forward of research/next with DF115_COMPLETE DF116_COMPLETE DF115_DF116_INTEGRATED.
- Closed research (README): Brotli explicit programs measured, not adopted (per-page read pricing is DF116's);
  LZ4 minimal restart state verified, not adopted (bounded by the 36% replay share; dictionary rebuild limits);
  SST LZ4 blocks cheap. Adopted: hard-page memo.
