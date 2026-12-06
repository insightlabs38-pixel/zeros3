# MA212: Old key cuts recover V4 page identity under localized edits

**PROMISING PREVIEW**, not selected. The current V4 reader accepts a
well-formed directory independent of cut policy. Retaining previous
first-key boundaries with an 8 KiB minimum-anchor fill can recover exact
page bytes after local changes. Ordinary fallback remains before/after
saturation; publish no new layout format, hazard model, or storage claim.

| 16,384-object trace | Stock object bytes reused | Min-fill anchored |
|---|---:|---:|
| Early insert | 0.0% | 98.6% |
| Boundary churn | 0.0% | 98.6% |
| Hot updates | 49.3% | 98.7% |
| Scattered | 64.7% | 64.7% |
| Append | 99.1% | 99.1% |
| No-op | 100.0% | 100.0% |

Native 72 traces, four transitions, two sizes and two input seeds.
Additional 144 stress transitions tested page density. In sparse churn
at stage 24 the unchecked cut created 30 object pages, p10 2.42 KB
(decimal 2,420 B); the fill guard held 20 pages and p10 9,428 B, versus
19 on stock. Final checkpoint bytes 565,220 stock vs 565,226 fill.
The min-fill rule applies to inherited boundary cuts, not every possible
page; terminal partial pages may be smaller. No stable speed gain.

Second capture still had no real jointly aligned runs in the three
localized edit profiles at 16,384. In the counterfactual, padding
1.5–4.1 KB could theoretically align about 97–98% of the raw file, but
does not create real reflink support. The next audit should actually
publish and reopen sparse padded copies on scratch, verify all rows and
proofs, and distinguish extra allocated blocks from extra logical bytes.

Exact min-fill source SHA-256
6923beca6780bdb7861a45abc4bf9ea1fe5d20db2f4058a53faf74a56833c8d6.
Native generation model, hash chain, fault/cuts, concurrent consolidation,
older-reader/version bodies and official DF45 guard passed under race
(28.369 s), standalone build and vet passed. No change to selected overlay.
