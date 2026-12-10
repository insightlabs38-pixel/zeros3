# LR433: borrowing idle reserve avoids resets, but did not beat the fixed split

13,440 exact signed responses on the same official archives and native structured/root holdouts. Four counterbalanced rotations per phase length. No fallback, deep Verify; all arms stayed below the combined nominal cap. The test-only oracle lends only unused decoded-window capacity during known metadata-only phases and preserves decoded/first-touch state. It is not safe proof for dynamic production admissions.

| Phase length | Fixed-off CPU | Reset oracle CPU | Preserve-and-borrow oracle CPU | Window hits: fixed / borrow |
|---:|---:|---:|---:|---:|
| Two sweeps | 1.575× | 1.789× | **0.985×** (0.893–1.163) | 40 / 40 |
| Five sweeps | 3.435× | 1.760× | **0.996×** (0.876–1.149) | 160 / 160 |

Ratios compare paired ordinary CPU to the fixed 1 MiB arm. Borrowing succeeded at preserving cache state and eliminated the reset penalty, but had **no consistent gain beyond the simpler fixed share**, despite knowing phase boundaries. Hold adaptive splitting for this footprint. No default beyond the preceding opt-in result. Raw alloc fields are cumulative (no pre-arm memory snapshot); no allocation claim is made for this experiment. For a future allocation rerun, take runtime.ReadMemStats(&a) before timing each policy arm.
