# Reproduce LR65

Use Go 1.27.0 Linux amd64, Python 3, GNU coreutils. The current standalone engine was held at SHA-256 2d73ea4efbaaf4a0784bc7f3b82fd0e64e05506e8b23bb09acb738d8b5845799: closed DF42 plus preferred patches through MA113 capacity. The older source for the independent ELF .text pair is SHA-256 543541a4f4b8bafa16c957352ffc78db0c80fbb74b003f6c0e0bb6f839daa380 (the LR64 baseline). Apply the versioned tested patches as specified in the audit patch ledger.

Use LR64/REPRODUCE.md to generate the DLL fixtures and the five stock pairs' raw inputs. The four assisted histories need LR64 V2 65536-byte rich envelopes in that same artifacts directory. The loader checks both original and basis SHA before admitting an assisted envelope. Use the pinned receipts for all downloads. The test suite never executes a corpus executable or minified script.

    C=/absolute/path/to/LR65/code
    P=$(mktemp -d)
    bash "$C/prepare-fresh.sh" /old/zeros3.go /current/zeros3.go "$P/fresh"
    cp /current/zeros3.go "$P/"
    cp "$C/v4/"*_test.go "$P/"
    cd "$P"
    go test -c -o "$P/lr65.test" zeros3.go *_test.go
    ./lr65.test -test.v -test.run '^TestLR65(Synthetic|PartialRead)$'
    export LR65_RAW=/path/to/LR64/artifacts LR65_FRESH="$P/fresh" LR65_LR64=1
    for i in 1 2 3 4 5; do
      GOGC=100 GOMAXPROCS=1 GOMEMLIMIT=900MiB taskset -c 8 ./lr65.test -test.v -test.run '^TestLR65Replay$' > "run-$i.log"
    done
    python "$C/summarize65.py" run-*.log
    go test -race -v -run '^TestLR65(Synthetic|PartialRead|Replay)$' zeros3.go *_test.go

Use an allowed idle CPU in place of 8. Range timing is in-process on precompiled programs using exactly the stock shared operation executor and a raw memory basis. Cache charges are retained array/slice capacities consistent with stock accounting, not RSS. Cache simulation is a separate 24,000-request equal-byte model with two-hit admission and four quotas, not a service benchmark. Compiled-program sizes and ordered base ranges are exact per test. Run mode order was fixed; do not treat small latency differences as reliable service results.
