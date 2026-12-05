# Reproduce MA77

Use closed DF39 `a87a40f288f58495b4ec8049522ff31cd2fb4d43` and Go 1.27.0.
Verify `raw/source.sha256`. Acquire the five pinned checkpoint ranges with
LR46's `code/acquire.py`, compare to the published manifests, and set
`MA76_CORPUS` to the acquisition directory. Copy
`../MA76/code/ma76_test.go` next to the engine for the shared source fixture
and ReaderAt helpers. No weights are included in this audit.

1. Baseline: copy `ma77_test.go`, `ma77_probe_test.go` and
   `ma77_writes_test.go` into stock scratch. Candidate: apply
   `patches/final.patch`, include `ma77_direct_test.go` as well. Run
   `go test -run '^TestMA77' -v zeros3.go ma76_test.go ma77*test.go`.
   Compare all transcript lines beginning `ma77-exact`. Re-run the
   candidate under `-race`, and use the normal root test suite files and
   original model fixtures for the targeted authority/native receipt.
2. Benchmark `BenchmarkMA77Fit`, `BenchmarkMA77Codecs`,
   `BenchmarkMA77NarrowAndPatch` and `BenchmarkMA77SparseGate` under the
   same CPU affinity and Go configuration. Here GOMAXPROCS was 2 with
   GOGC=54. Repeat three or four times and alternate variant order.
   `code/medians.py` reports medians and ranges from preserved Go logs.
3. Individual patches are baseline-relative alternatives. Use
   `python3 code/candidates.py baseline.go scratch.go comma_options` and
   gofmt instead of stacking potentially overlapping patches. Some
   options require the related earlier candidate (`estcache` requires
   `fusedhist`; `fpword` requires `fpscratch`; `rankbound` uses
   `sharedelta`). All timings are local and do not measure network I/O.
