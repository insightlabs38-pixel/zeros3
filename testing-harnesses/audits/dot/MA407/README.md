# MA407: bounded shortlist in two actual optimizer graphs

**Complete, native scope evidence for MA404.** Alternate original and bounded top-rank functions in the same process while retaining the native feature extraction, posting lookups, verification, delta candidate encoders and option generation. Disk plan cache disabled equally. The fixture has 28 new families × three versions plus DF24's initial families, with and without common boilerplate.

Both variants produce the exact same option graph digest (all options, order, components and modeled sizes); verified match and encode counts are identical (642 encodes in the low overlap case, 1,020 in the common-boilerplate case). Median measured rank time was ~2.77 ms versus ~2.81 ms in the first graph, ~8.38 ms versus ~7.55 ms with boilerplate. Both full graph timings are noisy; ranking runs for only a few milliseconds of work in each graph. Do not present a whole-optimizer throughput win from this run. MA404's broad-fanout microbench separately tests rank work rather than encode noise.

Reproduce on MA382 overlay: apply trace.patch (instrumentation only), copy the Go files into the native root, and run `go test -run '^TestMA407RankInGraph$' -count=1 -v`. The trace build is not an engine candidate and intentionally does not provide a valid cache producer table.
