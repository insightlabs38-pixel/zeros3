# Reproducing MA74

Use closed DF39 `a87a40f288f58495b4ec8049522ff31cd2fb4d43`, Go 1.27.0.
Check `raw/source.sha256`. `patches/final.patch` is self-contained and only
touches the audited range in zeros3.go. Variants are standalone alternatives,
not sequential patches. There is no persistent data/format change.

The pinned `testing-harnesses/z3/qcore` reference holds the C-oracle hashes.
`code/rewrite_conformance.py` mechanically directs its original vector
generator and checks at the engine's equivalent prefixed symbols. In a clean
DF39 checkout with a scratch copy of zeros3.go, copy `code/ma74*test.go` there,
run that adapter on `qcore/conformance_test.go` as `ma74_conformance_test.go`,
and copy the two `qcore/testdata/golden*.txt` files to local `testdata/`.
Provide a tiny `ma74_lookup_test.go` in package main so the direct comparison
calls `ncQcore_iq4Index(v)` for the new cases; for stock call
`ncQcore_bestIndexInt8(&ncQcore_kvaluesIQ4NL,v)`. The included `build.sh`
does this for isolated cases with `MA74_QCORE` pointed at that qcore checkout.
Leave `QCORE_WRITE_GOLDEN` unset. The goldens' source and exact hashes
are in `raw/golden-pin.txt`.

Run `go test -run '^(TestMA74.*|TestConformanceGolden.*|TestFMA32Exact)$'
zeros3.go ma74*test.go` (one line). Run the concurrency test first in a
separate race-instrumented invocation to ensure a cold initialization and
then run the other scoped tests under race. Native engine tests are in the
ordinary root suite; names and individual statuses are recorded in
`raw/native-model-only.txt`. Historical feature fences need the pinned old
source commits locally and a real installed Go compiler on PATH. Use
GOFLAGS="-p=1 -buildvcs=false" for these historical standalone builds
when a shallow audit checkout otherwise prevents VCS stamping. The suite
does not require old commits on writable branches.

Run `go test -run '^$' -bench '^BenchmarkMA74' -benchtime 100ms zeros3.go
ma74*test.go` for interleaved stock/candidate comparisons. Run one cold-init
bench at a time and do not run it under race. It resets the process-local
sync.Once between timings; concurrent tests always start a fresh process.
Use `python3 code/summarize.py raw` for the supplied ranges and medians.
Cumulative B/op is not RSS. Wall time and weighted arithmetic gains depend
on the CPU and holdout distributions; report them as separate envelopes.
