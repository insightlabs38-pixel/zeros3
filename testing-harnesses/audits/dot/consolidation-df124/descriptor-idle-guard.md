# Descriptor cache: exact no-idle guard

Native commit `8ae005dd75e2165a9f206d6de47d7ca5dcfcaba7`. Track the number of mapped descriptors with no active holders, under the existing cache mutex. Once that count is zero, skip the eviction walk. The same descriptors remain eligible in the same LRU order; the patch does not trim on release, cap active readers, or change byte verification.

In three bracketed runs with every descriptor initially held, the guard alone reduced median full burst cost from **5.49 to 3.72 ms at 1,024 files** and from **66.15 to 17.00 ms at 4,096 files**, beating both stock flanks in every wide bracket. An earlier three-arm screen had a **36.56 ms** stock median at 4,096, so treat those durations as this host's workload, not a universal speedup. At 80 files the isolated median was 0.168 vs 0.169 ms. [Isolated brackets](descriptor-idle-brackets.log) · [Three-arm screen](descriptor-three-arm-screen.log).

At cap 64, the 1- and 32-file warm workloads reopened zero files with either engine (median 19.02→19.46 ns and 33.26→33.57 ns). The 96-file rotating case kept the same one-open-per-miss and allocation count; timing was mixed (two candidate rounds faster than both flanks, two slower, one between). [Steady controls](descriptor-steady-brackets.log). No service-tail or memory claim.

The guard alone leaves the incumbent number of idle FDs after a burst. The separate trim arm reduced 4,096→256 idle FDs, but release-order-dependent reopen behavior is not part of this patch. [Reproducible burst test](descriptor-burst-benchmark.go.txt) · [Steady test](descriptor-steady-benchmark.go.txt). Run with `go test -run '^$' -bench 'Benchmark(PackFDCappedBusyAudit|DescriptorSteady)' -cpu=1` in a disposable checkout with the corresponding test file copied to the root as a `_test.go`.

Focused ordinary and race (11 groups each), eight additional ext4 race runs, four retire-all controls, source map, producer verification and both Linux builds passed. Replay from exact DF124 matched the engine and ten test files. This change has not yet undergone the combined gate.
