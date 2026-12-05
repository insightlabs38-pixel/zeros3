# Reproduce LR45

Use closed DF39 `a87a40f288f58495b4ec8049522ff31cd2fb4d43` and Go 1.27.0.
Check `raw/source.sha256` and `raw/fixtures.txt`. Set `MA73_GOFMT` to the
Linux amd64 toolchain's gofmt binary (data only), `LR45_SOURCE` to the pinned
engine, `LR45_TAR` to the prior NGINX tar fixture, and `LR45_LUA_BASE` /
`LR45_LUA_TARGET` to the untampered Lua version tar pair in the corpus (matching
hashes identify the exact bytes). The NGINX, source and executable target
changes are generated, not claimed as authentic release pairs. Only the Lua
targets here are consecutive unmodified release tar files. You can run the
synthetic and real-store cases without the external fixture panel.

1. Copy `zeros3.go` and `code/{ma73_test.go,ma73_extra_test.go,ma73_disk_test.go,lr45_test.go}`
   to isolated scratch directories. Build stock, `bound`, `bound-left-neartie`
   and `lru` using the equally named patches (not stacked). Run
   `go test -run '^TestLR45NativePanel$' -v zeros3.go *test.go` in each.
   `MA73_LARGE=1 go test -run '^TestMA73FileAboveAuthorityCutoff$'
   -v zeros3.go *test.go` reproduces the original disk-based stress control.
   Compare record hashes and logical encode read counters. Repeat
   `-bench '^BenchmarkLR45Native$'` in three alternating runs with fixed
   CPU affinity and GOMAXPROCS. Do not compare wall time to paper results.
2. Use the `alias.patch` or the mutually exclusive
   `bound-left-neartie-alias.patch` in an isolated checkout. Copy
   `lr45_{alias,cross,cert}_test.go` too. Run
   `go test -v -run '^(TestLR45AuthAliases|TestLR45CertificatesGeometry)$'
   zeros3.go ma73_test.go ma73_extra_test.go lr45_test.go lr45_alias_test.go
   lr45_cross_test.go lr45_cert_test.go` (join onto one line), with and without
   `LR45_CROSS=1`. This compares cross-chunk certification to single-chunk
   certification; each run includes a no-provider control. Use `-race` for
   a scoped subset of source shapes and the descriptor regression.
3. Put the engine qualification test `code/lr45_engine_test.go` beside the
   pinned ordinary root tests. With the alias patch, run
   `go test -v -run '^TestLR45ActualStoreCASAliases$' .`, both with and without
   `LR45_CROSS=1`. It obtains the actual CAS rows from a real PutObject,
   runs the native codec via the ordinary authority ReaderAt, and proves
   output with a separate ReaderAt without aliasing. The prototype does not
   add a production caller. Also run the ordinary DF30 ZW3 and windowed
   authority suites listed in the report.
4. Summarize raw native and matched tables with `python3 code/compare.py raw`.
   Logical bytes exclude the initial anchor scan unless explicitly marked.
   They are not physical traffic or total parsed bytes. Fixed chunks are a
   controlled ideal-boundary experiment, not a new format.
