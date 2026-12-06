# Reproduce MA189
Start with the cumulative engine through MA188, SHA-256
`99a599714c65fef386a45d6754e141a3f26bbbafd6e3d52390176a0727e0ddf4`.
Use the Linux amd64 Go toolchain, test shim and go.mod from LR125 for scratch
benchmarks, or the frozen engine test suite for native qualification.

- Main experiment: put base engine, go.mod, test shim and ma189_test.go.txt
  (renamed .go) into work/ then run `python3 "$AUDIT/code/experiment.py"`.
  Run duplicates.py immediately afterward to include duplicate census modes.
  experiment-initial.py reproduces the earlier panel without mode 4.
- Run `(cd work; GOMAXPROCS=2 GOFLAGS="-p=1 -buildvcs=false" go test -c -o ../lab.test)`.
  Use `MA189_N=131072 MA189_SHAPE=dup MA189_PHASE=full MA189_REPEAT=9 MA189_MODES=0,8,10,9 ./lab.test -test.v -test.run '^TestMA189Locator$'`.
  Shapes: uniform, dup01, dup, dup50, skew. Integer modes: 0/9 baseline,
  1 short sort, 2 wider, 3 skip self-copy, 4 short+wider, 5 permutation carry,
  6 combine, 7 short+carry, 8 unconditional exact census, 10 sampled census.
- Native inventory: generate LR125 fixtures under fresh directories. For
  repeated copies add dup_fixture_test.go.txt to the minimal test tree
  as a Go file; run TestMA189BuildDuplicatePacks under a fresh MA189_DUPROOT.
  Set MA189_ROOT to that fixture and run TestMA189Inventory with modes 0,8,10,9.
- Exact candidate: patch a separate clean MA188 engine with bounded-sort.patch.
  Use MA188's whole OpenStore harness; both build labels use the identical
  settings and CPU mask. Copy ma189_sort_test.go.txt into the frozen native suite.
  Run `go test -race -count=1 -run 'Test(MA189(SmallBucketOrder|LargeLocatorOrder)|FB03_Loc(OpenEquivalence|OpenAllocs|MergeModel|ForcedCollision)|DF21LocatorRuns(Differential|StalePack|Lifecycle|RowFormat))$'`.
- Archive receipts: `tar -xzf raw/receipts.tar.gz`, and use LR125's summarize.py
  on selected-open*.log for elapsed times and allocations.
