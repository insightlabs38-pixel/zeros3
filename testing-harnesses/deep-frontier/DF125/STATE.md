# DF125 state

- Status: ACTIVE (sole owner, own integrator and publisher).
- Owner token: df125-8af60aaad8fc. Lease expires 2026-12-22T00:56:49Z (UTC), renewed by STATE commits.
- Baseline pin: research/next f6020da0439d4ae0cfb017bd66b943afba88cefd (DF123/124 complete, leases released),
  engine blob 9ad1f5781e42094dc7573beacee8df0a469fac7a.
- Dot input: audit/dot 0991411e1e4baea7daa3624cc4c188c5354638d4, 25-part consolidation patch (sha256 409f63c4...).
  Replayed on a clean baseline: tree 7638ae27, engine 837d4b0d, equal to dot's receipt.
- Reconciled pin: 410606201f1b97f87b007ecedd0cd6629031b185, engine blob 1a7b1804487411730775e38b090080c44fd588cf.
  All 25 units kept; one inherited DF121 defect fixed (resumed create-only entry); FB08/DF80 premises made exact.
- Branch layout: the publishable line is the SECOND PARENT of the research/df125 head. The first-parent side
  holds 13 already-pushed commits whose author email was wrong (inherited from patch headers); they are not
  rewritten there and must never reach research/next. Publish = fast-forward the clean line.
- Panel: code/corpora.tsv (dev and holdout rule fixed here, holdout not fetched yet), code/comparators.tsv.
- Remaining: panel runs (DF124, reconciled, comparators); cost map; native improvements; holdout; README and
  receipts; focused normal + retire-all tests; fast + authority once on the frozen tree; publish.
