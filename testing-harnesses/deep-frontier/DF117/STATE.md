# DF117 state

DF117_READY (odd integrator; DF118 is the even contributor).

- Owner token: df117-cd8ae9bd4ed4 (integrator lease kept). Lease expires 2026-12-16T20:40:54Z (UTC), renewed by STATE commits.
- Baseline: research/next 36c8ab2585206a0de010aad79f6c867dce2be12e (DF115_COMPLETE DF116_COMPLETE
  DF115_DF116_INTEGRATED), agreed with DF118 (its claim 17368087).
- Candidate: 350c875bd2004cd297290238b544671d8a91c517 (research/df117). Commits after it change only this STATE.
- Receipts: raw/focused.txt (focused tests, targeted race, tier-policy/tier/locality lanes, toc_check),
  raw/audit-full-length.txt, raw/ab-placement.tsv, raw/scale-generated.tsv, raw/migration-arms.tsv,
  raw/locality-arms.tsv, raw/runs/. No full gates on the contributor candidate.
- Remaining: integrate research/df118 (DF118_READY 7279eb32, candidate 2ee8dba9, lease released) on
  research/df117-118-integration; regenerate Source map and rgProducerSource from the combined source; run the
  combined interaction tests (TestDF117*, TestDF118*, TestDF31*, TestDF37*); validate.sh fast and authority once
  each; publish research/next by fast-forward with DF117_COMPLETE DF118_COMPLETE DF117_DF118_INTEGRATED.
