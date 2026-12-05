# Reproduce LR46

Use Go 1.27.0, Linux amd64, closed DF39
`a87a40f288f58495b4ec8049522ff31cd2fb4d43`. Verify `raw/source.sha256`.
The repository contains no raw model weights. Acquire the public ranges with
`python3 code/acquire.py corpus-local`; compare the resulting five JSON
manifests with `corpus/`. The Go harness verifies the requested slices again.
Set `LR46_CORPUS` to the absolute path of that output directory.

1. Copy the pinned engine to scratch and apply `patches/shared-decode-setup.patch`
   (or generate its split with `python3 code/rewrite_native.py OLD NEW` then
   gofmt). It is just an interface for testing a prepared decoder, not cache
   integration. Copy the Go tests except `lr46_direct_test.go`. Build with
   `go test -c -o research.test zeros3.go lr46*test.go`.
2. Run `LR46_SPARSE=0 ./research.test -test.run '^TestLR46NativeBank$' -test.v`
   and repeat with `LR46_SPARSE=1`. The logs in `raw/` are source for
   `code/aggregate.py`. Run `TestLR46CombinedPortfolio` and feed its log to
   `code/portfolio.py`; mode-dependent bank fees are not already in that
   Go log. `TestLR46Refinement` checks standard and compact readers.
3. Run `TestLR46NativePrefixCache` and `TestLR46SharedPrepareConcurrent`;
   build with `-race` for the scoped race receipt. On pinned CPU affinity
   with GOMAXPROCS=2, run `BenchmarkLR46Replay`,
   `BenchmarkLR46RefinementDecode`, and `BenchmarkLR46PrefixCache` three
   times with 100–175ms minimum per case. Allocation is per operation, not
   RSS. In the cache panel the five fixed traces are controlled
   sensitivity lanes, not real production access distributions.
4. To independently qualify the direct-native patch, apply
   `patches/direct-native-flat.patch` to untouched DF39. For differential
   and benchmark builds, also apply the decode setup split (or run its
   generator after the direct patch) and include the direct test. Run
   `TestLR46DirectFlat` and `TestLR46NativePrefixCache`, alternate both
   binaries for `BenchmarkLR46Replay`. Build/vet and run the selected
   ordinary native tests from `raw/native-suite.txt` on the direct patch
   **without** the decoder split. `code/medians.py` computes the timings
   from the saved Go outputs.
