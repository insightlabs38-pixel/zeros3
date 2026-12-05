# Reproduce MA75

Use closed DF39 `a87a40f288f58495b4ec8049522ff31cd2fb4d43` and Go 1.27.0.
Check the pinned digest in `raw/source.sha256`. Keep the stock and candidate
in separate scratch directories. Apply `patch -p1 < patches/final.patch`
to the candidate. The simpler patches are alternatives based on the same
engine, not cumulative. Reconstruct candidates via
`python3 code/candidates.py base.go output.go comma_separated_options`
followed by gofmt, or apply their stored patch.

1. Copy `code/ma75*test.go` alongside zeros3.go in both directories. Run
   `go test -run '^TestMA75' -v zeros3.go ma75*test.go`. Run the candidate
   again with `MA75_REQUIRE_QUEUE=1 MA75_REQUIRE_STATS=1`; these two checks
   require behavior deliberately absent from the base. Run this scoped
   invocation under race. No external datasets are necessary for the
   audit panel; the generated raw fixture is opened through the real native
   parser. The ordinary float case uses the real model encoder.
2. With the pinned ordinary root tests and selected engine, run the model
   suites shown in `raw/native-final.txt`. They cover reconstructed model
   data, quantized derivations, closure, feature behavior and range sizing.
3. Alternating the order, run
   `go test -run '^$' -bench '^BenchmarkMA75' -benchtime 80ms zeros3.go ma75*test.go`,
   repeating three times at the same CPU affinity and GOMAXPROCS (here 2).
   [The summarizer](code/summarize.py) calculates medians and extrema from
   the preserved interleaved logs. B/op is allocator traffic, not RSS.
