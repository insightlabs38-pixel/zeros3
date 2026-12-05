# MA37: bound first-build groups independently of steady residency

**Verdict: keep the guarded adaptive prototype.** It applies only when there are no bound sidecars, the configured runtime threshold is below 32,768 records, and stock would initially construct more than 16 runs. It leaves the configured runtime limit, active-sidecar and small-inventory paths, default 1 Mi-record setting, and verification unchanged. The fixed 32,768-row control stays reproducible, not a new default.

### Native packed indexes, same initial inventory

Median of three rotated comparisons at the 512-record steady setting. Peak RSS rise is sampled rather than an absolute safety bound.

| Primary digests | Policy | Initial births | Cumulative initial index writes | Sampled RSS rise |
| ---: | --- | ---: | ---: | ---: |
| 16,384 | stock | 64 | 3,610,176 B | 26.48 MB |
| 16,384 | adaptive | 5 | 1,083,904 B | 3.23 MB |
| 16,384 | fixed | 1 | 1,089,792 B | 3.68 MB |
| 131,072 | stock | 128 | 26,074,496 B | 29.19 MB |
| 131,072 | adaptive | 5 | 8,639,552 B | 11.99 MB |
| 131,072 | fixed | 5 | 8,639,552 B | 11.89 MB |

The small gate-off inventory had the same eight births, one final run and identical write bytes in stock and adaptive. Healthy sidecars wrote nothing on repeat reopen. On the large counted cases, the candidate had the exact complete physical copy set and preferred tier; stock can change equal-tier physical ties even on an untouched gate-off reopen, documented in [identity](IDENTITY.md). No byte or tier regressions were seen.

**Tradeoffs:** the adaptive rule limits staging for medium inventories where the full 32,768 target is unnecessary. The fixed control leaves fewer durable runs in that size, a real alternative for deployments that prioritize fewer run probes. Warm and eviction-hinted probe counts and timings are preserved, but they do not establish a broad point-read win. At the large size, adaptive/fixed have the same physical shape and still showed considerable hinted-cold wall variation.

**Boundary proof:** append 32 genuinely valid previously-uncovered pack files to an inventory with bound healthy sidecars. The guarded candidate still creates the stock 32 runs before the ordinary merge policy. Existing-sidecar load, spill and purge thresholds are not reconfigured. Oversized individual input packs still form a group alone.

**Identical native archive inventories:** on the same sealed snapshot, with 5,284 ordinary small-object fragments from three archive releases, the forced-boundary build wrote 1,309,664 → 625,072 B (−52%) and birthed 21 → 6 runs. In the naturally sealed gate-off snapshot, both paths birthed 16 runs and wrote exactly 1,533,156 B. Every healthy native run rebound with zero writes and passed deep verification. Both archive routes and the existing-sidecar boundary were exercised with signed exact reads.

Five focused tests, four focused race tests, and the standalone standard-library build passed. The tied physical primary witness was reproduced on untouched stock; complete physical copies and preferred tiers were unchanged.

[Tested adaptive patch](patches/adaptive.patch) · [Fixed grouping control](patches/fixed.patch) · [Build policy](DESIGN.md) · [Reproduce](REPRODUCE.md) · [Receipts](raw/)
