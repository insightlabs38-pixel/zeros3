# Reproduce MA34

Linux amd64, Go 1.27.0, Git, bash, taskset, Python 3. Work in a disposable copy of this audit folder. Use the unmodified DF37 source package and MA33 audit folder for tests and paired bench summarization. MA33's receipt script supplies the original curl/Lua/nginx release bytes; MA34's held-out releases are obtained separately at their published SHA-256.

    export A=/path/to/MA33 S=/path/to/DF37 BRIDGE=/path/to/MA33-dev-archives
    bash code/build.sh "$S/zeros3.go" "$A"
    bash code/screen.sh raw "$BRIDGE"
    python3 "$A/code/summarize.py" raw screen >raw/screen.tsv
    bash code/acquire.sh fixtures/holdout
    bash code/confirm.sh raw "$PWD/fixtures/holdout"
    for g in held-encode held-replay; do python3 "$A/code/summarize.py" raw "$g" >"raw/$g.tsv"; done
    bash code/qualify.sh "$S" "$PWD" "$A" "$BRIDGE" slot

For measured selection use `patches/slot.patch`; it includes exact prior initialization and the lifetime-bound model slot. `slot-unitwire.patch` is a tested alternative that fails a wider CPU cell, not a recommendation. `header.patch` separately improves the explicit metadata primitive but is not included; the broader initial `all.patch` is not a recommended combination either.

Use the corrected owned-output header probe under `variants/stock/diagnostic.test` and `variants/header/diagnostic.test` with `MA33_FIXTURES="$BRIDGE" -test.bench '^BenchmarkMA34HeaderOwned$'`. To compare exact Go large allocation classes run `BenchmarkMA34FreshWindow` with 64 iterations of the stock and slot diagnostic tests. Do not use it for an RSS guarantee. The per-window Go type sizes and measured fresh heap B/op differ conceptually.

For race, run the named package tests on the slot variant as `go test -race -run '^TestMA34' zeros3.go ma33_test.go ma33_native_test.go ma34_test.go` in that generated source directory. The old signed harness is reused unmodified from MA33, only for disposable local native stores; it checks exact output and authority route, not peak performance. Phase logs joined by file markers can be split for the paired summary script.
