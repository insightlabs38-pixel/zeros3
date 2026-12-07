# MA340: One-pass binary manifest verdict construction

**Verdict: no default.** DF48 verifies every row before allocating the derived preview. The alternative fills preview rows in the semantic hash-verification loop, preserving accepted verdicts and refusal diagnostics, but allocates the entire preview on late refusal. All measurements exercise the real parser on generated binary manifests, not end-to-end mark time.

| Rows | Valid stock / candidate / stock-repeat | Late-invalid stock / candidate bytes/op |
|---:|---:|---:|
| 1 | 482 / 498 / 474 ns | 224 / 264 |
| 32 | 1,554 / 1,516 / 1,739 ns | 224 / 1,504 |
| 512 | 19.29 / 18.57 / 18.25 µs | 224 / 20,704 |
| 16,384 | 544 / 546 / 563 µs | 224 / 655,584 |
| 65,536 | 2.159 / 1.949 / 2.170 ms | 224 / 2,621,664 |

Valid allocation counts and bytes were unchanged. At 65,536 rows late refusal was also 25% slower than first stock. The late-invalid input recomputes the inner checksum, so the test exercises semantic validation rather than an early checksum refusal. Preserve the patch for comparison; favor eliminating separate retained metadata or verified work without giving up allocation-free rejection of the row vector.

Reproduce on MA339 engine SHA-256 fdd3343cf895fdfdbc84262599bf24793fa29b2517ce6bf9e08ae16c11b92402. Copy the three Go test files from code/ into a clean isolated directory alongside the engine; use old-adapter.go.txt in place of ma340_adapter_test.go for stock, apply fused-preview.patch for the candidate (engine SHA-256 35543ad0268647dfd7c6511838168ebf9b8b541da729e8b1ebc8270dc51e59f0). Run the MA340 tests and benchmark five samples per arm in stock/candidate/stock order, with GOMAXPROCS=2; aggregate.py and raw logs are included.
