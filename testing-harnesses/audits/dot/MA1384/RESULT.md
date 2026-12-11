# MA1384: URL-encoded LIST key append microbenchmark

No engine changes. Two alternative implementations append byte-identical uppercase percent encoding, tested across all byte values and typical/list-like keys. Five native Go 1.27 rounds per shape with identical preallocated capacity; zero measured allocations for each encoder. The table class uses the existing unreserved-byte predicate to build its 256 entries.

| Input shape | Existing | Table append | Table + append clean runs |
|---|---:|---:|---:|
| Short path | 39 ns | 31 ns | 28 ns |
| Long clean name | 779 ns | 394 ns | 294 ns |
| Long path with separators | 1,112 ns | 888 ns | 759 ns |
| Mixed path | 74 ns | 61 ns | 71 ns |
| Mostly escaped | 969 ns | 821 ns | 853 ns |
| Entirely escaped | 986 ns | 814 ns | 788 ns |

Runs win clean paths; the simpler table wins mixed and mostly-escaped microbenchmarks. Neither microbenchmark changes the signed path or implies the same speedup on XML listings. Next test should scope candidates to XML key rendering only and evaluate complete signed pages before preferring either.
