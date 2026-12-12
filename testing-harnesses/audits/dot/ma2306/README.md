# MA2306: size pack-verification scratch from validated entries
For the full pack verifier, keep all checks, decoding, order, callbacks and returned pack identity. Allocate the reusable stored and logical buffers to the largest already validated index lengths rather than two 256 KiB ceilings. No change to the index validity checks. All 90 real verification receipts matched identities, entry lists and every decoded callback payload on five lanes.

| Pack | Candidate allocated bytes vs both stocks | Process CPU vs stocks |
|---|---:|---:|
| Small raw | .583 / .582 | .946 / .968 |
| Small preset | .425 / .428 | 1.058 / 1.051 |
| Native cold | .632 / .636 | .936 / 1.050 |
| Mixed preset + TAR windows | .744 / .735 | 1.015 / 1.027 |
| 256 KiB raw record control | 1.000 / 1.000 | 1.026 / 1.027 |

Allocation is a scoped full-verify win, not RSS or full repack time. The up-front lengths pass cost CPU in a few lanes. Compare a bounded lazy growth path to avoid a second scan before selecting. Reproduce with bash ma2306/run.sh.
