# MA110 reproduction

Go 1.27.0. Use tested DF41 source with preferred patches through MA108, SHA-256 d265557a625d57f1bc51d57725ca66a97b7f1466cb311ede3b8b01c6f6c50c76. No MA109 experimental patches. Include five historical CLR assets from MA100 and seven official releases from LR63. Include 11 existing DEXs from the LR61 source receipts in the native wire comparison.

    C=/absolute/path/to/MA110/code
    P=$(mktemp -d)
    mkdir -p "$P"/{base,table,tokens,clauses,mask,all,arena}
    cp /path/to/baseline.go "$P/base/zeros3.go"
    for v in table tokens clauses mask all; do
      python "$C/candidates110.py" "$P/base/zeros3.go" "$v" "$P/$v/zeros3.go"
      gofmt -w "$P/$v/zeros3.go"
    done
    python "$C/arena110.py" "$P/base/zeros3.go" "$P/arena/zeros3.go"
    gofmt -w "$P/arena/zeros3.go"
    for v in base table tokens clauses mask all arena; do
      cp "$C/"{cil110_test.go,native100_test.go,sinks101_test.go} "$P/$v/"
    done
    cp "$C/arena110_test.go" "$P/arena/"
    bash "$C/runvariants110.sh" "$P" base table tokens clauses mask all arena
    "$P/arena.test" -test.v -test.run '^TestMA110Arena$'
    bash "$C/bench110.sh" "$P" body base table tokens clauses mask all
    bash "$C/bench110.sh" "$P" native base table tokens clauses mask all
    bash "$C/bench110.sh" "$P" arena base arena
    for v in base arena; do
      "$P/$v.test" -test.v -test.run '^TestMA100NativeManaged$' > "$P/$v.native.log"
    done
    python "$C/compare-wire.py" "$P/base.native.log" "$P/arena.native.log" 138

Set MA110_CLR and MA100_MANAGED as colon-separated paths/globs. For body/native timing use the two held-out release targets, Immutable 9.0.4 and fixture-body. Set MA110_CPU to an allowed idle core. Tests and reads use assemblies as inert bytes. Method-level batch receipts are not whole-service throughput. For the historical qualification copy the preferred arena code and arena110_test.go to an exact DF41 test checkout; run managed scoped historical tests plus fidelity+arena race, vet, and single-file build.
