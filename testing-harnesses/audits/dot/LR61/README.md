# LR61: exact short-prefix directories for managed replay

**EFFECTIVE for local DEX replay.** Five fresh-process comparisons include directory construction. Published patch preserves wire, symbol ordinals, prefix widths, unresolved errors, and component authority.

| Real DEX | Baseline median | Candidate median | Allocated baseline→candidate |
|---|---:|---:|---:|
| AntennaPod 3.13.0, Nov 25 holdout | 275.6 ms | 210.7 ms | 55.27→56.77 MB |
| Calendar 24 main | 173.6 ms | 111.9 ms | 34.96→35.71 MB |
| KISS 229 main | 42.7 ms | 32.9 ms | 9.84→10.18 MB |
| KISS 229 secondary | 9.0 ms | 8.5 ms | 2.58→2.66 MB |
| Loop 2.3.2 main | 301.4 ms | 218.2 ms | 62.35→63.83 MB |

A lead-byte radix pass narrows sort work without changing full-prefix rules. An exact full two-byte presence/rank directory covers appropriate K0=2 tables. For K0=3/4, bounded open addressing stores ordinals and verifies the original short key, retaining the original search for misses, overflow, collisions and longer widths. Ten controls show that locality caches reduce cost without large storage but lose to the confirmed candidate; fixed wide groups and general Go maps were slower or costlier here. No full MPHF was imported, and no random-query or streaming-prefetch win is claimed.

Seven browser full PDFs (133 pages) and one full publisher HTML article informed the experiments. 24,023,142 authentic tokens matched in ten isolated modes across six choices of wire K0/auto. The final candidate matched 96 whole wire/output receipts and 1,310,720 independent prefix probes against both enabled and disabled candidate lanes. Study includes independently acquired AntennaPod and five unchanged CLR controls.

Allocation cost is up 2.2–3.4% in these workloads. The small KISS response ranges overlap, so no small-file speed claim. Numbers are native local replay, not signed HTTP or peak-RSS results. [Papers](PAPERS.md) · [Method](METHOD.md) · [Reproduce](REPRODUCE.md).

Focused historical managed tests, two race-enabled fidelity suites, standalone vet and the single-file executable build passed.
