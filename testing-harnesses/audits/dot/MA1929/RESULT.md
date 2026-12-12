# MA1929: Generation proof benefits from disposable-directory handling

Actual readAuthSimilarityGeneration on one frozen 40-run manifest.
Every verified catalog/run digest, total run size, and returned report
matched in all 12 runs. This phase closes each reader after proof;
no query directory is retained by either arm.

| Mode | CPU ms | Wall ms | Allocated MB |
|---|---:|---:|---:|
| Existing | 40.52 | 38.85 | 5.08 |
| Avoid decoded directory | 44.37 | 43.29 | 3.93 |
| Also bound body read buffer | 43.54 | 42.26 | 3.33 |

About 35% less total allocated in the bounded arm, but no CPU win in
this cohort. A private scratch reusing a transient decoded directory
can achieve the memory goal without decoding it twice; test against
the same full proofs before choosing an implementation.
