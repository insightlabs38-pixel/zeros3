# MA1890: Whole-Verify authority scratch holdout

Stock DF79 versus serial reused scratch and up to two private workers.
Actual auth migration/repack of edited Go 1.27 archive/compress/encoding
tar data, SHA-256
`4b522e40fa52f5a0dc5533e844a7dc0b4916bf63c512e1024ae6b55e96b0e1dc`.
No-authority negative control also retained. 36 full reports matched.

| Lane | Bodies | Stock / serial / two-worker wall ms | Allocated MB |
|---|---:|---:|---:|
| Small, many | 28 | 22.75 / 21.16 / 14.70 | 17.53 / 10.54 / 10.97 |
| Wide, fewer | 12 | 100.50 / 104.47 / 71.43 | 46.25 / 43.32 / 43.62 |
| No authority | 0 | 10.60 / 9.89 / 9.90 | 8.56 / 8.55 / 8.56 |

Medians of four rotated repeats. The serial candidate is a total
allocation improvement, not a dependable wall speedup. Two workers
reduced wall in this isolated test, but wide CPU increased ~4.5%;
there is no foreground or peak-memory qualification yet. Keep
parallelism separate from the selected MA1889 patch.
