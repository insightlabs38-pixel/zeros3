# DF113 state

- Status: DF113_READY. Candidate a5b1de45bbfa59fe715491b109a6b436b0cfdeb2 (research/df113), frozen.
- Owner token: df113r-dc838112eaf8, released (lease ended at the freeze, 2026-12-16T06:55Z); prior token
  df113-a9e504b776c1 expired 2026-12-16T03:35:00Z. Next owner step: integration on research/df112-113-integration.
- Baseline: research/next aad58753eed8bee18da5e77d9fccb7a55d18a853.
- Checks on the candidate: go test -run TestDF113 ok 20.5 s; TestDF113Store race ok 47.7 s. No full gates
  (they run once on the integrated tree).
- Carried to integration: Parquet parsed-recipe parse through DF112 repDerivedOf (retained bytes charged);
  rgReplayCost index reconciliation with DF112 (SST); producer stamp and source maps regenerated last.
- Integration (research/df112-113-integration): claimed by dfi113r-8079de7883ea, baseline research/next aad58753,
  merge of DF113_READY a5b1de45 + DF112_READY 88285fbf. Lease: active, expires 2026-12-16T08:40:00Z (UTC), renewed 07:07Z.
  Done: Parquet recipe cache via repDerivedOf (TestDF113RecipeCache, race), replay table SST 8 / Parquet 9,
  producer stamp and maps regenerated. Remaining: fast and authority once; publish to research/next.
