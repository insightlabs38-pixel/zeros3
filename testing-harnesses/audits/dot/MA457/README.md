# MA457: avoid proving a full Zstandard match to qualify its first four bytes
**Prefix gate promising, XOR variant not selected.** The match-model hash chain currently computes the longest match for each candidate, then uses only the condition that at least four bytes match. The candidate compares four bytes directly after the same range checks; both actual longest-match calls remain. Hash, chain visit budget, candidate order, and format are unchanged. A separate patch tries word XOR/trailing-zero detection for the remaining length comparisons.

| Native proxy | Prefix vs stock | XOR on top of prefix |
|---|---|---|
| Parse, real model enabled | Pooled medians lower in 8/8 (6–28%), 4/8 lower in both orders | Pooled higher in 7/8 |
| Whole reconstruction | Pooled medians lower in 8/8 (3–42%), 6/8 lower in both orders | Pooled higher in 6/8 |
| Encoding/skeleton and compressed bytes | Exact | Exact |

Matched cloud wall time has large order outliers. The prefix gate warrants binary-corpus and existing store-range qualification before selection; the XOR patch does not. No storage claim. Every 3rd block checkpoint was emitted for the case identity panel. Across A/B/C the per-case digest of exact unit bytes and checkpoints/skeleton was identical, the same model blocks were used, and the original encoded Zstandard bytes were recovered. Separately checked every first-mismatch offset in lengths 0–129.

Base: selected DF49 overlay `5c28820eead7f5248225849c8c23af1a99b3262227c8e6d57614d5a0252d08ac`. Prefix: `b36d9efd6aa130d1312b3c3bfea97304af867b21c7965f1fff1c59e8edcc6844`. XOR atop prefix: `c5ae889ef04f5487aece27be70f6b406d0c6320347c1d45168a34d41a331b21d`.

Use MA455 fixtures and ma455_entropy_test.go with ma457_match_model_test.go. Run `go test -run '^TestMA457' -v -count=1` on each variant, and `go test -run '^$' -bench '^BenchmarkMA457' -cpu=1 -benchmem -benchtime=100ms -count=2` in A/B/C then C/B/A order. Compare receipts with MA455 compare_go_bench.py. Benchmark is bounded to actual parse and whole reconstruction, not cold or concurrent serving.
