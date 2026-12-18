# Namespace key comparisons: direct byte/string ordering

Replace the scalar byte loop with direct Go relational comparisons. The same byte ordering remains for binary keys, UTF-8, prefixes, and empty keys. No unsafe conversion, dependency or on-disk change. On the measured Go 1.27 Linux amd64 toolchain, the direct form made no allocations; the trial library/generic calls copied 1,024-byte keys and are not carried.

- Isolated comparator: 1,000-byte shared prefix **671 → 19.7 ns**, equal long keys **733 → 20.6 ns**. A short immediate mismatch was ~2.7 → 4.1 ns in isolation.
- On committed/reopened stores, 880-byte-common-prefix point hit **5.36 → 1.38 µs**, miss **5.17 → 1.19 µs** (both 3/3 against both controls); 128-row continuation **149.8 → 76.7 µs** (2/3). Short point hit **434 → 373 ns**; the first short-scan result was 33.31 vs 33.77 µs and did not qualify by itself. Point allocations remained unchanged.
- Independent rotating mixed lookup/continuation workload: one in five deep-key operations **4.58 → 2.61 µs**, all deep **13.17 → 4.34 µs**. Both beat both flanks in 4/4 brackets with the same allocation. Short-only **1.77 → 1.75 µs** (3 wins, one loss); no claim of a universal short-key win. The first-byte special-case arm did not earn its complexity.

Qualified exact row and comparator oracles, focused namespace and LIST tests, normal/race signed XML, producer identity, namespace source-map anchors and both Linux builds. The patch still replays from the DF124 pin; the earlier strict combined gate does not cover this engine.

[Micro oracle/benchmark](namespace-compare/compare_test.go.txt) · [micro summary](namespace-compare/micro-summary.txt) · [durable point/scan benchmark](namespace-compare/serving_test.go.txt) · [serving summary](namespace-compare/serving-summary.txt) · [mixed benchmark](namespace-compare/mixed_test.go.txt) · [mixed summary](namespace-compare/mixed-summary.txt) · [signed checksums](namespace-compare/signed.sha256).
