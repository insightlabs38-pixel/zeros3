# MA2165: Typed keeper iteration through a full optimizer plan

Two pinned release source families, each six actual published authority records. One uses four pieces per record and current physical pricing; the other 128 pieces and recompressed pricing. Both run with no plan cache and a warmed plan cache. Keep pricing logic fixed and change only whether the incumbent keeper decodes digest strings or uses original typed pieces.

All 40 plans retain exact decisions, six reported changes, component and option counts, and CDC/current/local/optimized state including modeled read cost. No apply. The tested plan-cache reuse counters are not part of the identity projection, and measurement excludes fixture creation.

| Full dry plan | Allocation | Paired CPU | Paired wall |
| --- | ---: | ---: | ---: |
| Curl, no cache | 1.000× | 0.993× | 0.982× |
| Curl, warm cache | 0.998× | 1.048× | 1.099× |
| Zstd, no cache | 0.988× | 0.864× | 0.866× |
| Zstd, warm cache | 0.970× | 0.928× | 0.960× |

Medians of five pairs. Zstd allocation wins all pairs; CPU and wall on the warm case win only three. The 34–42% isolated keeper saving is a 1–3% allocation change in the tested whole wide plan and below the margin in the narrow control. This is a local simplification candidate, not a large whole-planner optimization. Use the MA2161 source generator, then this independent test.
