# MA4774 complete: guarded persisted LIST reduces allocations

Test-only current DF123/124 candidate: select the one-locator path
once per page, only at 128 or more rows and with a persisted
locator level. Route counters show it activates on the 768-row
persisted fixture, not the resident, legacy or 20-row controls.
Exact signed bytes/headers, manifest errors and released descriptors
matched in ordinary and race.

Four persisted LISTs allocated 3.01 MB versus 3.40 MB stock,
about 12% less (race 3.67 MB vs 4.06 MB). Ordinary medians
4.70 vs 5.43/4.89 ms beat both controls in only 3/6 rounds.
Race beat both in 5/6. This independently confirms a memory
improvement; it weakens the blanket timing claim from the first
fixture. Keep test-only until realistic wide persisted demand and
concurrent serving justify a production change.
