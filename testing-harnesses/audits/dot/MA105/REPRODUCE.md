# MA105 reproduction

Use closed DF41 0b19341d42fc7d41d35b5f1b88e9794040a7d427 plus the measured candidate stack up through MA104. The exact MA104 source is the base of ownedcompact.patch. Go 1.27.0 on Linux amd64, GOMAXPROCS=1/GOGC=100 for benchmarks only. Build isolated test binaries so each result is priced from native DEX without changing the production branch. Native release hashes and acquisition are in MA100, LR59 and LR60.

    C=/absolute/path/to/MA105/code
    P=$(mktemp -d)
    mkdir -p "$P"/{base,bits,owned,ownedbits,compact,ownedcompact,pages,slab32}
    cp /path/to/measured/MA104/zeros3.go "$P/base/"
    python "$C/variants.py" "$P"
    python "$C/compact.py" "$P"
    python "$C/pages.py" "$P"
    sed 's/const shift = 9/const shift = 11/;s/8 KiB slabs/32 KiB slabs/' "$P/pages/zeros3.go" > "$P/slab32/zeros3.go"
    gofmt -w "$P"/*/zeros3.go
    for v in base bits owned ownedbits compact ownedcompact pages slab32; do
      cp "$C"/*_test.go "$P/$v/"
      (cd "$P/$v" && go test -c -o "../$v.test" zeros3.go *_test.go)
    done
    export MA100_MANAGED='/fixtures/*.dex:/fixtures/*.dll:/releases/*.dex:/releases/*.dll'
    for v in base ownedcompact pages; do
      "$P/$v.test" -test.v -test.run '^Test(MA100NativeManaged|MA105ReplayContract|MA105GenericWalk)$' > "$P/$v.exact.log"
    done
    python "$C/compare.py" "$P/base.exact.log" "$P/ownedcompact.exact.log"

Set MA100_MANAGED to Loop 2.3.2, Calendar 24, and both KISS 229 DEX files for price comparisons rather than repeatedly encoding all wire controls in benchmark setup. Set MA105_CPU to one allowed CPU. Then:

    bash "$C/bench.sh" "$P/bench" "$P"/{base,bits,owned,compact,ownedbits,ownedcompact,pages}.test
    python "$C/summarize.py" "$P/bench"

For managed qualification use the pinned root tests and fixture directories alongside only the candidate source; run the managed root suite, fidelity race subset, standalone vet, and standalone build. The compact patch is source-only; no encoder/decoder format migration. Slab patches are incremental on ownedcompact, with the larger slab incremental on the smaller. Do not stack the independent bitmap control on the qualified patch without new price evidence.
