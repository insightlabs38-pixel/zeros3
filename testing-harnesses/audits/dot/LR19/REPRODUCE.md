# Reproduce LR19

Use Linux amd64, Go 1.27.0 and Python 3, a separate native DF33 root test tree, and disposable cache/scratch. In new scratch, copy zeros3.go and go.mod from 0905867a182544959692acbef8fc6bce9179aab8, apply MA29/patches/final.patch and use the LR19/code files. The expected MA29-relative zeros3.go SHA-256 is fb0eea9ef08fc0a25899c527a1899c149fc7efac6043afc4fddcf5c102eb1a20. Build the exploratory tests by supplying explicit files rather than implicitly building every staged variant in the directory.

    mkdir -p raw
    go test -c -o layout.test zeros3.go layout.go layout_test.go
    ./layout.test -test.run '^TestLR19' -test.v > raw/exact-and-retained.log
    for i in 1 2 3 4 5; do
      GOMAXPROCS=4 ./layout.test -test.run '^$' -test.bench '^BenchmarkLR19Layout$' -test.benchtime=28ms > raw/layout-$i.log
    done
    bash run-native.sh /path/to/DF33-root-tests
    bash qualify.sh /path/to/DF33-root-tests
    bash bridge.sh /path/to/DF33-root-tests
    python3 summarize.py > raw/metrics.tsv

The native runner generates two compaction fixtures once. The runner uses test-only Go overlays; no protected branch is edited. Native range receipts compare full outputs and physical reader work for all three variants on shared fixtures. The bridge uses exactly the same compiled native binary with a research-only selector to arbitrate map vs wire. The detector intentionally fails if the purported fixture has fewer than 128 descriptors or silently routes a direct range via CDC. Cold refers to parsed-root cache cleared, not physical cache eviction. Retained.tsv refers to live heap after GC, and metrics.tsv includes separate temporary allocated bytes/op.

The compact-root-after-ma29 patch is the exact selected experiment. Its no-memo counterpart is a same-base ablation, not cumulative. Production source contains no test-only switching environment variable. Keep maintenance and durable root publication unchanged. The source ledger includes legitimate open PDFs; raw artifacts never contain paper copies or binaries.

For the valid-root differential fuzzer, put candidate.go as zeros3.go with valid_fuzz_test.go and go.mod in an otherwise clean scratch module. Run go test -run '^$' -fuzz '^FuzzLR19ValidRootProjection$' -fuzztime=10s -parallel=2. It covers both selector sides, fully valid native roots and full digest projection without relying on external access.
