# Reproduce LR67

Linux amd64, Go 1.27.0, Python 3. Source zeros3.go SHA-256: bf7a8e68343c784afc36d7bd595d296f316c7f866933295a2cb3e7a27e332970, closed DF42 plus the cumulative preferred stack through [MA115](../MA115/REPRODUCE.md). Do not apply the alternate MA115 patches in sequence. Use a disposable directory. For the three controlled inputs, copy pinned DF42's testing-harnesses/z3/clrz3/testdata/fixture-{body,earlytype,r0}.dll. No downloaded binary needs to run.

    S=/path/to/audit/dot/LR67
    W=/absolute/disposable/work
    cd "$W"
    cp "$S/code/"*_test.go .
    python "$S/code/restore-inputs67.py" "$S/raw/original-receipts.tsv" "$S/raw/extra-receipts.tsv" "$W/inputs"
    go test -c -o lr67.test zeros3.go capture67_test.go archive67_test.go
    LR67_INPUTS="$W/inputs/original/*.dll:$W/fixture-*.dll" LR67_OUTPUT="$W/capture" ./lr67.test -test.v -test.run '^TestLR67Capture$'
    LR67_INPUTS="$W/inputs/holdout/*.dll" LR67_OUTPUT="$W/holdout" ./lr67.test -test.v -test.run '^TestLR67Capture$'
    python "$S/code/topology67.py" "$W/capture" "$W/holdout" > topology.tsv
    export LR67_CORPUS="$W/capture:$W/holdout" GOMAXPROCS=1 GOGC=100 GOMEMLIMIT=900MiB
    ./lr67.test -test.v -test.run '^TestLR67Archive$' > archive-screen.log
    LR67_CAPS=16384,32768,65536 LR67_MODES=solo,adjacent,kind,adjacent-dual,kind-dual,owner-dual ./lr67.test -test.v -test.run '^TestLR67Archive$' > guard-screen.log
    LR67_MODES=solo,adjacent-frame,kind-frame,owner-frame ./lr67.test -test.v -test.run '^TestLR67Archive$' > frame-screen.log
    for budget in 65536 262144; do
      LR67_CACHE=$budget LR67_MODES=solo,adjacent,kind,owner,adjacent-frame ./lr67.test -test.v -test.run '^TestLR67Archive$' > "cache-$budget.log"
    done
    python "$S/code/summarize67.py" --raw archive-screen.log > archive-screen.tsv
    python "$S/code/summarize67.py" archive-screen.log > archive-ratios.tsv

Output structural bytes, exact recipe/component order and checksums are the deterministic comparison. Raw stopwatch fields include local fsync, pager and harness scheduling effects; the guard, microframe and cache screens overlapped in the experiment and their timings do not justify CPU or p95 latency claims. The cold probe has a fresh decode cache but not a discarded kernel page cache. No signed HTTP inference is warranted. The logical LRU budget excludes map/list bookkeeping and bytes owned by the native decoder.

For the focused race run, make a fresh directory containing directory symlinks for the three captured Newtonsoft releases and three holdout Reflection.Metadata releases. Set LR67_CORPUS to that directory, LR67_CACHE=65536, LR67_MODES=solo,adjacent-dual,adjacent-frame, and run the archive test binary built via the same go test -c command with -race. See raw/race.log. Repeat the geometry receipt with:

    python "$S/code/verify-receipts67.py" archive-screen.log guard-screen.log frame-screen.log cache-65536.log cache-262144.log
