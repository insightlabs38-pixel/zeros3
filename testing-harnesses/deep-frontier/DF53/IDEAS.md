# DF53 ideas (stable IDs)

| ID | Mechanism | Evidence / opportunity | Limits / dependencies | Next experiment | Owner |
|---|---|---|---|---|---|
| D53-I1 | One index per base per pass: keep pass-1 tables for bases pass 2 needs (instead of rebuilding) | pass 1 + pass 2 rebuild each predicted base once more (~10% of authentic first-pass CPU) | table memory: 16-32 MiB per 1 MiB base; needs admission against the 64 MiB scratch | order pass-1 bases so a base's targets' predictions complete before its table is released; count builds | DF54 |
| D53-I2 | Cheaper trial pricing: every trial envelope is DEFLATE-encoded to price it (~20% of first-pass CPU) | dev profile (xdDeflate) | exact price needs the real envelope; a bound could prune losers only with measured regret | price loc>0 trials only when their program's estimate is within x% of loc 0; regret on dev+holdout | DF54 |
| D53-I3 | MatchLocal bestNear (~27%) | dev profile | output must be byte-identical (programs are hashed into option envelopes) | profile bestNear's probes; layout without changing candidate order | DF54 |
| D53-I4 | Smaller anchor tables (8-byte slots at load <= 1/2, ~30x the base) | insertM is cache-miss bound | identical match results require the same drop behaviour (Slots, MaxProbe) | 2-level table with identical probe semantics; equality test vs current | later |
| D53-I5 | Nested whole-read schedule (D42-I5 carried) | DF42: 1.4 s / 1.8 GB alloc per 50 MB ZW3 history | not remeasured here | DF42 attr lab on the current engine | DF54 |
| D53-I6 | Union index for non-region discovery's serial refine path (memOpts) | that path still rebuilds per target | serve policy uses region discovery | measure under Discovery != region | low |
