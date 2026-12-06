# Reproduce MA182
Apply patches/selected.patch to MA178 SHA-256 dc1f33205c6e06a131db5864e2fcd7146f48178f834c95ae71aa62b27acca06d, or run code/gen.py against that engine and gofmt. Selected SHA-256: 1d69b3bed7ce42821874f2556f6b66f2b06baf9f9a701285d4e2010e0c648b7b.

Build separate Go 1.27 test modules with abort_test.go and the standalone put helper. Run BenchmarkMA182AbortBuffers with -benchmem at pinned P2, GOGC=73, 120ms, three independently ordered runs. Repeat the first-read, sink-put, and successful controls at P4, 300ms. Include the native root tests and testdata for affected and race checks (no standalone put helper in native runs). See exact test names in raw/native.log and raw/race.log.
