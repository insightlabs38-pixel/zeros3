# MA982: dense small-page SQLite construction merits an isolated timing follow-up

Pinned integrated DF65/DF66. Three new real SQLite fixtures passed 48 timed ordered page/node/recipe proofs and six complete native reconstructions with identical representation IDs across arms. 64 KiB windows apply only to ≥1 MiB inputs with ≤1 KiB pages. Source bytes returned are exact in all cases. Counts are ReaderAt calls, not disk calls.

| Fixture | Source | ReaderAt calls | CPU ratio | Wall ratio |
|---|---|---:|---:|---:|
| current-1024 | file | 5215 → 83 | 0.802 | 0.845 |
| current-1024 | manifest | 5215 → 83 | 0.959 | 0.934 |
| current-4096 | file | 626 → 626 | 0.746 | 0.743 |
| current-4096 | manifest | 626 → 626 | 0.780 | 0.784 |
| current-512 | file | 17783 → 140 | 0.814 | 0.834 |
| current-512 | manifest | 17783 → 140 | 0.871 | 0.899 |

Call reductions reproduce on both small-page fixtures. Initial elapsed timing looks favorable, but the intentionally unchanged 4 KiB control also moved 22–25% in this run. Do not claim those timings as a speedup. Independent fresh processes, A/A controls and the lean parser harness are the next test. No production or file format change here.
