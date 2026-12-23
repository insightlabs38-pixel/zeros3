# D61-P / D52-I4: actual v2 pack record framing in planner prices
Independent exact owner DF139 8c8941471b643db3f833a6246fb3f0795041c396 / engine blob 93e4d6b121baf1c85a95bea369802a5ec3e09c7c. Current new packed record header+index actually 68B (DF52/61); some prices still conservatively use 96B. Controlled experimental source patch replaces 13 planner/authority pricing references with the v2 68B constant; staging/physical reservation upper bounds and source transfer contracts unchanged. This is deliberately a v2-only ablation against new native stores, **not** a valid mixed-format production implementation or current-storage price correction.

Actual two cohorts: 156 changed real CLDR version objects from two pinned releases, and 192 4KiB selections from three actual historical source revisions. Full native ordinary ingest, archive-profile global optimizer Apply=true, actual archive settlement/GC/repack, close/reopen, verify-deep and every current body byte-exact. Two stock/candidate interleaved processes.

| Cohort | Stock modeled plan bytes | v2-modeled | Stock settled allocated B | Candidate |
|---|---:|---:|---:|---:|
| CLDR 156 | 79,350 | 79,210 | 557,056 | 557,056 |
| Source 192 | 206,455 | 205,195 | 724,992 | 724,992 |

Both exact body representation SHA and retained content SHA are unchanged across all four processes, option counts, applied count and pin/delta counts identical. Serialized summary plan SHA changes because modeled costs are different, not because selected physical body identities differ. Logical filesystem sums differ by a few dozen bytes from receipts/metadata, allocated bytes unchanged. CPU mixed. Thus the concern is legitimate cost calibration (modeled estimates here -0.18%/-0.61%) but no demonstrated native storage or access win on these two actual source families.

Resolution: hold the v2-only pricing source variant. Do not unconditionally lower all framing estimates: older v1 packs, current-storage pricing, plan cache producer/policy and actual staging limits need specific handling. Revisit in records/metadata-dense balanced candidate decisions, preferably carry the real format explicitly through policy/cache identities. No native production change or cumulative work.
