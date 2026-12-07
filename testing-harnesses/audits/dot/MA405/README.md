# MA405: avoid single-slice sketch goroutines and merge

Call the same rolling scanner directly when one slice covers every window. The B6 worker and serial lane share one loop. The region extraction keeps its threshold, density limit, ordering and hooks. Multiple slices keep the original scheduling.

4 KiB feature allocation dropped 3,968 → 2,544 B/op and median latency 46.5 → 24.8 µs; 64 KiB went 40,768 → 30,448 B/op and 461 → 409 µs. A 5 MiB control retains previous parallel partitions; no separate large-input improvement claim. Random/repeated data, exact boundaries and multi-slice inputs matched both old implementations. Reproduce on MA411: copy tests into native checkout and run go test -run '^TestMA405' -bench '^BenchmarkMA405' -count=3 -benchtime=150ms.
