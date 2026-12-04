# Reproduce MA33

Use Linux amd64, Go 1.27.0, Python 3, curl and taskset. Check out the ordinary DF37 test package at `d168103a8cfccac9ca1e5a5ae8bb4426bd7b6356` without audit overlays. Copy this audit folder into disposable scratch, leaving the project worktree and its data stores alone.

    audit=$PWD
    src=/path/to/DF37
    mkdir -p raw fixtures
    cp "$src/testing-harnesses/deep-frontier/DF0/corpus.json" raw/incumbent-corpus.json
    python3 code/acquire.py raw/incumbent-corpus.json dev fixtures >raw/acquire-dev.tsv
    python3 code/acquire.py raw/incumbent-corpus.json holdout fixtures >raw/acquire-holdout.tsv
    for v in stock ring+tables+fuse ring+contiguous+tables+fuse; do
      w="variants/$v"; mkdir -p "$w"
      python3 code/variant.py "$src/zeros3.go" "$v" "$w/zeros3.go"
      gofmt -w "$w/zeros3.go"
      cp code/primitives_test.go "$w/ma33_test.go"
      cp code/writer_test.go "$w/ma33_writer_test.go"
      cp code/native_test.go "$w/ma33_native_test.go"
      (cd "$w"; go test -c -o confirm.test zeros3.go ma33_test.go ma33_writer_test.go ma33_native_test.go)
    done
    bash code/confirm.sh raw "$audit/fixtures"
    bash code/qualify.sh "$src" "$audit" ring+tables+fuse

The patch-ready suite candidate is `patches/core.patch`. `plus-contiguous.patch` covers a separate, regression-gated candidate. `all.patch` is the first screen with wide input accumulation and tail materialization but without the fused output; it is not an adoption patch. Individual mechanisms are named patches and their source generator modes. None affect bytes on disk intentionally.

Linux-only valid-match and parallel exactness tests use `code/concurrent_test.go` with the three named files shown above (copy it as `ma33_concurrent_test.go`). From the generated core directory:

    MA33_FIXTURES="$audit/fixtures" go test -race -run '^TestMA33' zeros3.go ma33_test.go ma33_writer_test.go ma33_native_test.go ma33_concurrent_test.go
    go test -run '^$' -fuzz '^FuzzMA33ValidMatch$' -fuzztime=25s -parallel=2 zeros3.go ma33_test.go ma33_writer_test.go ma33_native_test.go ma33_concurrent_test.go

Core and stock matched byte-for-byte native and writer trace identities (60 lines). `raw/*-all.log` are joined, identified original benchmark tapes. Split on the file markers to rerun `code/summarize.py raw confirm` or `code/summarize.py raw native`. The original test freeze hash lists the first version of the signed verifier; the later harness adds the necessary normal Store reopen after the incumbent preparer closes it. Candidate source hashes did not change.
