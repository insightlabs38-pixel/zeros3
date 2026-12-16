# MA4082 / MA4112: hold CLR scratch/count despite exact allocation gains

The first build of the experiment used a field name that collided with
an existing method. MA4112 changed only the private field name, retained
the compile refusal and ran the actual ordinary/race checks. All 2,472
pinned Roslyn components, exact MGS1 output and verified work matched.
Managed lifecycle passed on both lanes. No engine patch promoted.

| Arm | Median bytes | Median allocations | Median elapsed | Paired elapsed wins |
|---|---:|---:|---:|---:|
| Stock | 272,062,264 | 1,090,814 | 0.941 s | — |
| Bounded scratch | 263,303,272 | 944,154 | 1.005 s | 2/5 |
| Count-only | 266,607,184 | 1,015,221 | 0.981 s | 2/5 |
| Both | 257,848,192 | 868,561 | 1.133 s | 2/5 |

The combined variant saves 14.21 MB and about 20.4% of allocation calls
in one authentic replay but both factors lack an elapsed win. The stock
on this experiment is measured independently from MA4078 (different
experiment scaffolding). Keep layout sizing MA4108 separate.
