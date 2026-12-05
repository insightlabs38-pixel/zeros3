# Reproduce MA76

Use Go 1.27.0 (Linux amd64 here) and verify the closed DF39 engine digest in
`raw/source.sha256`. Acquire the checkpoint slices using LR46's
`code/acquire.py`; pin its five manifests in `LR46/corpus`. Export
`MA76_CORPUS` to that acquisition. The harness checks the actual extent
SHA-256 again before using any source bytes.

* Scratch stock uses only `ma76_test.go` and `ma76_writer_test.go`.
  Candidate uses the chosen tested patch and also `ma76_keyproxy_test.go`,
  `ma76_group_test.go` and `ma76_leaders_test.go`. Run
  `go test -run '^TestMA76' -v zeros3.go ma76*test.go` with
  `MA76_FLOOR=1` for the candidate only. Exclude the special
  `ma76_qrows_test.go` from standard builds.
* Compare every line beginning `ma76-out` between baseline and candidate.
  Native root checks use the pinned source tree, its matching ordinary
  test files and original z4 model fixtures under `testing-harnesses`.
  The relevant native tests and race invocation appear in the receipts.
* With each version, `go test -run '^$' -bench 'BenchmarkMA76'` selects
  relevant cases when individual subbench regexes are specified. Run
  variants alternately on a fixed pair of cores at GOMAXPROCS=2 and
  GOGC=54. The captured minimum durations span 115–155ms. Timings report
  CPU/allocator costs in controlled processes, not throughput of a network
  service. `code/medians.py` parses repetitions without discarding extrema.
* For exact attempted producer-row counts only, generate a temporary
  instrumented copy with `code/instrument_rows.py`. Compile that file
  alongside `ma76_test.go` and `ma76_qrows_test.go` and run
  `TestMA76QuantScoredRows` in isolation. Never apply instrumentation to
  engine code or use it for performance timing.
* Individual patches are alternatives against the same pinned engine;
  use `code/candidates.py baseline.go variant.go options` and gofmt when
  combining. Do not blindly stack overlapping patches.
