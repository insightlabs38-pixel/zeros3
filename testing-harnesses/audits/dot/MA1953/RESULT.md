# MA1953: Proven zero spans can skip region scanning, but false positives matter

For a span proven all zero, a buzhash window has one fixed value.
Skip the scan only if that value cannot contribute at the current
sampling level. All level choices, positional hashes and streaming
B6 signatures are unchanged, including a level-zero control.
No holes are inferred and the streaming path reads its ordinary bytes.

| 33 MiB file, streaming | Stock CPU ms | Scalar zero-check CPU ms |
|---|---:|---:|
| Sparse with nonzero patches | 225.20 | 174.17 |
| Mostly zero but failed full proof | 211.38 | 259.49 |
| Archive bytes | 222.45 | 207.78 |

Four rotated pairs. The 32 MiB in-memory sparse fixture
also fell 50.11→32.37 ms CPU, but the false-positive path
prevents selection. Test a cheaper complete verification, not
more reliance on samples alone.
