# Reproduce MA178
Go 1.27. Apply `patches/selected.patch` to MA177 SHA-256 b1abc170cc85399d581c1c1fcfc0cf30cdafc334e3437341098ecb355115222d, or run `python3 code/gen.py BASE | gofmt`. Result: dc1f33205c6e06a131db5864e2fcd7146f48178f834c95ae71aa62b27acca06d.

Build baseline and candidate as separate test binaries with `code/panel_test.go` and `code/put_test.go`. Run the exact same `-test.run '^$' -test.bench '^BenchmarkMA178NativePublication' -test.benchmem -test.v` panel with alternating binary order and GOGC=73. Use pinned P2 (220ms) and P4 (120ms), both default /tmp and explicit ext4 TMPDIR. Run `code/summarize.py raw` to reproduce medians and verify frame identity.

Use the native root tests and testdata plus panel and guard tests for affected tests and race. Do not add the standalone put helper to the native suite. Build and vet the candidate single source file, and check the output of exact patch reapplication.
