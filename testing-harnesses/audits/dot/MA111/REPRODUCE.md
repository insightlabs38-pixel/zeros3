# Reproduce MA111

Use Go 1.27.0; exact closed DF41 plus preferred patches through MA110, source SHA-256 15e526b5216b7c3bd485d56f667b7b345929ce230bbc21c5c847936beb088aab. MA110 arena only, experiments excluded. Reuse five MA100 CLR fixtures and seven official CLR release artifacts from LR63. Exact asset receipts and acquisition are in those units.

    C=/absolute/path/to/MA111/code
    P=$(mktemp -d)
    mkdir -p "$P"/{base,scatter,typed,combined,count,sigcount,final}
    cp /path/to/MA110-checked-source.go "$P/base/zeros3.go"
    for v in scatter typed combined; do python "$C/slots111.py" "$P/base/zeros3.go" "$v" "$P/$v/zeros3.go"; done
    python "$C/count111.py" "$P/base/zeros3.go" "$P/count/zeros3.go"
    python "$C/sigcount111.py" "$P/base/zeros3.go" "$P/sigcount/zeros3.go"
    python "$C/count111.py" "$P/combined/zeros3.go" "$P/combined-count.go"
    python "$C/sigcount111.py" "$P/combined-count.go" "$P/final/zeros3.go"
    for v in base scatter typed combined count sigcount final; do
      gofmt -w "$P/$v/zeros3.go"
      cp "$C/"{slot111_test.go,count111_test.go,native100_test.go,sinks101_test.go} "$P/$v/"
    done
    for v in sigcount final; do cp "$C/sigcount111_test.go" "$P/$v/"; done
    bash "$C/build111.sh" "$P" base scatter typed combined count sigcount final
    for v in sigcount final; do "$P/$v.test" -test.v -test.run '^TestMA111SignatureCounts$'; done

Set MA110_CLR to the colon-separated twelve CLR glob paths for the fidelity proof. For scoped and whole timings set MA110_CLR and MA100_MANAGED to the two held-out releases, Immutable 9.0.4, and fixture-body. Set MA111_CPU to a permitted idle core, then use:

    bash "$C/bench111.sh" "$P" slots base scatter typed combined count
    bash "$C/bench111.sh" "$P" native base scatter typed combined count sigcount final
    "$P/sigcount.test" -test.run '^$' -test.bench BenchmarkMA111Signatures -test.benchtime=32x -test.benchmem
    python "$C/summarize111.py" "$P/bench-native"

For full wire test restore the twelve CLR files plus eleven DEXs from the earlier receipts as MA100_MANAGED, run TestMA100NativeManaged with -test.v on base and final, and use compare-wire.py base.native.log final.native.log 138. Copy the exact candidate into an exact root test checkout to run the scoped managed suite and fidelity race subset, vet and single-file build. Methods and signatures are data only.
