# Reproduction

Pin `insightlabs38-pixel/zeros3` to closed DF39
`a87a40f288f58495b4ec8049522ff31cd2fb4d43`. Expected engine SHA-256:
`4c796ba796b25b23ec94b718ef19056a8059a193cf4720fa11c8abc0c813737d`.
Use Go 1.27.0 and keep the experiment outside production branches. No fixture
downloads are required beyond the pinned source/toolchain. The Linux amd64
Go toolchain's `gofmt` is used as **data only**; this run's fixture SHA-256 was
`fe5c6dadec9921086c88f00a9b27dfd130b45c4bd331d7aed45ac20f41b77b8b`.
A different build of this program supplies a different holdout, so its artifact
identifiers need not match ours.

1. Starting from the same stock checkout, create two scratch directories with
   the pinned `zeros3.go`; copy `code/ma73*test.go` to both. In the candidate
   directory apply `patch -p1 < /path/to/ma73/patches/final.patch`. Individual
   patches are isolated alternatives, not meant to be stacked. The generator
   takes `source_path output_path comma_separated_variants`. Final features are
   `oracle,stats,varint,bounds,sample,tail,oneworker,segment,encodebuf,admission,pagering`.
2. Set `MA73_GOFMT="$(go env GOROOT)/bin/gofmt"` and run
   `go test -v -run '^TestMA73' zeros3.go ma73*test.go` in both. In the patched
   directory run this also with `MA73_REQUIRE_BOUND=1 MA73_REQUIRE_ADMISSION=1`.
   Do not enable `MA73_REQUIRE_BOUND` against stock: it exercises an optional
   local diagnostic setting with no possible positive sample step. The ordinary
   stock run already logs the bound disproof without this switch.
3. Run `go test -race -v -run '^TestMA73' zeros3.go ma73*test.go` with the
   patched settings and `MA73_LARGE=1 go test -v -run '^TestMA73FileAboveAuthorityCutoff$'
   zeros3.go ma73*test.go` in both directories. The latter needs roughly
   80–100 MiB temporary filesystem space per process. Compare the `ma73-disk`
   lines, and compare the nine `"type":"artifact"` rows and all rank rows for
   ordinary runs in both directories.
4. Compile the pinned ordinary root tests in a scratch copy alongside the patch.
   Run `go test -run '^(TestDF30(ZW3RoundTrip|ZW3Malformed|WindowedLifecycle|
   WindowedAblation)|TestAuthorityWindowed(Delta|MigrationReportsStagingENOSPC))$'`
   (join the regex onto one line). These exercise engine publication, re-open,
   proof and fallback, not just isolated codecs. The opt-in signed benchmark
   requires its own build tags and input panel; it is not part of this result.
5. Isolate changes via `code/candidates.py` or the individual patch, then run
   `go test -run '^$' -bench '^BenchmarkMA73(Cost|IndexSingle|WindowRead|Encode|PageFIFO)$'
   -benchtime 100ms zeros3.go ma73*test.go` across alternating stock/candidate
   order at least three times. Keep affinity and GOMAXPROCS constant. Parse
   the original results with `python3 code/summarize.py raw`. Observed ReaderAt
   bytes are logical inputs, not physical disk I/O; B/op is cumulative allocator
   traffic, not RSS. Individual elapsed samples on shared compute are noisy.
